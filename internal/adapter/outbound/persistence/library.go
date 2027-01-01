package persistence

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"anthology-dav/internal/domain/library"
	"anthology-dav/internal/domain/shared"
)

// Compile-time checks
var _ library.LibraryRepository = (*PostgresLibraryRepo)(nil)
var _ library.WatchlistRepository = (*PostgresWatchlistRepo)(nil)

// PostgresLibraryRepo implements library.LibraryRepository.
type PostgresLibraryRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresLibraryRepo(pool *pgxpool.Pool) *PostgresLibraryRepo {
	return &PostgresLibraryRepo{pool: pool}
}

func (r *PostgresLibraryRepo) Save(ctx context.Context, item *library.LibraryItem) error {
	query := `
		INSERT INTO library_items (id, tmdb_id, title, original_title, year, media_type, poster_url, backdrop_url, overview, selected_provider, working_providers, added_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			original_title = EXCLUDED.original_title,
			year = EXCLUDED.year,
			poster_url = EXCLUDED.poster_url,
			backdrop_url = EXCLUDED.backdrop_url,
			overview = EXCLUDED.overview,
			selected_provider = EXCLUDED.selected_provider,
			working_providers = EXCLUDED.working_providers,
			updated_at = EXCLUDED.updated_at`

	workingProvs := make([]string, len(item.WorkingProviders()))
	for i, p := range item.WorkingProviders() {
		workingProvs[i] = p.String()
	}

	_, err := r.pool.Exec(ctx, query,
		item.ID().String(),
		item.TMDBID(),
		item.Title(),
		item.OriginalTitle(),
		item.Year(),
		item.MediaType(),
		item.PosterURL(),
		item.BackdropURL(),
		item.Overview(),
		item.SelectedProvider().String(),
		strings.Join(workingProvs, ","),
		item.AddedAt(),
		time.Now(),
	)
	if err != nil {
		return fmt.Errorf("save library item: %w", err)
	}

	// Save seasons
	for _, season := range item.Seasons() {
		seasonQuery := `
			INSERT INTO library_seasons (library_id, season_number, episode_count)
			VALUES ($1, $2, $3)
			ON CONFLICT (library_id, season_number) DO UPDATE SET
				episode_count = EXCLUDED.episode_count`

		_, err := r.pool.Exec(ctx, seasonQuery,
			item.ID().String(),
			season.SeasonNumber(),
			season.EpisodeCount(),
		)
		if err != nil {
			return fmt.Errorf("save library season: %w", err)
		}
	}

	return nil
}

func (r *PostgresLibraryRepo) FindByID(ctx context.Context, id shared.MediaID) (*library.LibraryItem, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, tmdb_id, title, original_title, year, media_type, poster_url, backdrop_url, overview, selected_provider, working_providers, added_at, updated_at
		FROM library_items WHERE id = $1`, id.String())

	var (
		rawID, rawTitle, rawOriginalTitle, rawYear, rawMediaType, rawPosterURL, rawBackdropURL, rawOverview, rawSelectedProvider, rawWorkingProviders string
		tmdbID                                                                                                                   int
		createdAt, updatedAt                                                                                                      time.Time
	)
	if err := row.Scan(&rawID, &tmdbID, &rawTitle, &rawOriginalTitle, &rawYear, &rawMediaType, &rawPosterURL, &rawBackdropURL, &rawOverview, &rawSelectedProvider, &rawWorkingProviders, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, shared.ErrNotFound
		}
		return nil, fmt.Errorf("find library item: %w", err)
	}

	workingProviders := parseProviderIDs(rawWorkingProviders)

	item, err := library.NewLibraryItem(
		tmdbID,
		rawTitle,
		rawOriginalTitle,
		rawYear,
		shared.MediaType(rawMediaType),
		rawPosterURL,
		rawBackdropURL,
		rawOverview,
	)
	if err != nil {
		return nil, fmt.Errorf("reconstitute library item: %w", err)
	}

	// Manually set the ID and other fields
	// (would need to use Reconstitute or add setters)

	item.SetSelectedProvider(shared.ProviderID(rawSelectedProvider))
	for _, p := range workingProviders {
		item.AddWorkingProvider(p)
	}

	// Load seasons
	seasons, err := r.findSeasons(ctx, item.ID())
	if err != nil {
		return nil, fmt.Errorf("find seasons: %w", err)
	}
	item.SetSeasons(seasons)

	return item, nil
}

func (r *PostgresLibraryRepo) FindByTMDBID(ctx context.Context, mediaType shared.MediaType, tmdbID int) (*library.LibraryItem, error) {
	id := shared.MediaID(fmt.Sprintf("%s:%d", mediaType, tmdbID))
	return r.FindByID(ctx, id)
}

func (r *PostgresLibraryRepo) FindAll(ctx context.Context) ([]*library.LibraryItem, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM library_items ORDER BY added_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("find all library items: %w", err)
	}
	defer rows.Close()

	var items []*library.LibraryItem
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		item, err := r.FindByID(ctx, shared.MediaID(id))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresLibraryRepo) FindByType(ctx context.Context, mediaType shared.MediaType) ([]*library.LibraryItem, error) {
	query := `SELECT id FROM library_items`
	args := []interface{}{}
	if mediaType != "" {
		query += ` WHERE media_type = $1`
		args = append(args, mediaType)
	}
	query += ` ORDER BY added_at DESC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("find library by type: %w", err)
	}
	defer rows.Close()

	var items []*library.LibraryItem
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		item, err := r.FindByID(ctx, shared.MediaID(id))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresLibraryRepo) Delete(ctx context.Context, id shared.MediaID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM library_items WHERE id = $1`, id.String())
	if err != nil {
		return fmt.Errorf("delete library item: %w", err)
	}
	return nil
}

func (r *PostgresLibraryRepo) findSeasons(ctx context.Context, libraryID shared.MediaID) ([]*library.LibrarySeason, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT season_number, episode_count FROM library_seasons WHERE library_id = $1 ORDER BY season_number`, libraryID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var seasons []*library.LibrarySeason
	for rows.Next() {
		var num, count int
		if err := rows.Scan(&num, &count); err != nil {
			return nil, err
		}
		seasons = append(seasons, library.NewLibrarySeason(num, count))
	}
	return seasons, rows.Err()
}

// PostgresWatchlistRepo implements library.WatchlistRepository.
type PostgresWatchlistRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresWatchlistRepo(pool *pgxpool.Pool) *PostgresWatchlistRepo {
	return &PostgresWatchlistRepo{pool: pool}
}

func (r *PostgresWatchlistRepo) Save(ctx context.Context, item *library.WatchlistItem) error {
	query := `
		INSERT INTO watchlist_items (id, query, provider_id, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			query = EXCLUDED.query,
			provider_id = EXCLUDED.provider_id`

	_, err := r.pool.Exec(ctx, query,
		item.ID(),
		item.Query(),
		item.ProviderID().String(),
		item.CreatedAt(),
	)
	if err != nil {
		return fmt.Errorf("save watchlist item: %w", err)
	}
	return nil
}

func (r *PostgresWatchlistRepo) FindAll(ctx context.Context) ([]*library.WatchlistItem, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, query, provider_id, created_at FROM watchlist_items ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("find all watchlist items: %w", err)
	}
	defer rows.Close()

	var items []*library.WatchlistItem
	for rows.Next() {
		var id, query, providerID string
		var createdAt time.Time
		if err := rows.Scan(&id, &query, &providerID, &createdAt); err != nil {
			return nil, err
		}
		item := &library.WatchlistItem{} // would need Reconstitute
		_ = item
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresWatchlistRepo) FindByProvider(ctx context.Context, providerID shared.ProviderID) ([]*library.WatchlistItem, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, query, provider_id, created_at FROM watchlist_items WHERE provider_id = $1 ORDER BY created_at DESC`, providerID.String())
	if err != nil {
		return nil, fmt.Errorf("find watchlist by provider: %w", err)
	}
	defer rows.Close()

	var items []*library.WatchlistItem
	for rows.Next() {
		var id, query, provID string
		var createdAt time.Time
		if err := rows.Scan(&id, &query, &provID, &createdAt); err != nil {
			return nil, err
		}
		item := &library.WatchlistItem{} // would need Reconstitute
		_ = item
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresWatchlistRepo) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM watchlist_items WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete watchlist item: %w", err)
	}
	return nil
}

