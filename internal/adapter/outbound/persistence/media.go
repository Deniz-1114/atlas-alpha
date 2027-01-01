package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"anthology-dav/internal/domain/media"
	"anthology-dav/internal/domain/shared"
)

// Compile-time check
var _ media.MediaRepository = (*PostgresMediaRepo)(nil)

// PostgresMediaRepo implements media.MediaRepository using PostgreSQL.
type PostgresMediaRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresMediaRepo(pool *pgxpool.Pool) *PostgresMediaRepo {
	return &PostgresMediaRepo{pool: pool}
}

func (r *PostgresMediaRepo) Save(ctx context.Context, item *media.MediaItem) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		query := `
			INSERT INTO media_items (id, tmdb_id, title, original_title, year, media_type, poster_url, backdrop_url, overview, genres, selected_provider, working_providers, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			ON CONFLICT (id) DO UPDATE SET
				title = EXCLUDED.title,
				original_title = EXCLUDED.original_title,
				year = EXCLUDED.year,
				poster_url = EXCLUDED.poster_url,
				backdrop_url = EXCLUDED.backdrop_url,
				overview = EXCLUDED.overview,
				genres = EXCLUDED.genres,
				selected_provider = EXCLUDED.selected_provider,
				working_providers = EXCLUDED.working_providers,
				updated_at = EXCLUDED.updated_at`

		workingProvs := make([]string, len(item.WorkingProviders()))
		for i, p := range item.WorkingProviders() {
			workingProvs[i] = p.String()
		}

		_, err := tx.Exec(ctx, query,
			item.ID().String(),
			item.TMDBID(),
			item.Title(),
			item.OriginalTitle(),
			item.Year(),
			item.MediaType(),
			item.PosterURL(),
			item.BackdropURL(),
			item.Overview(),
			item.Genres(),
			item.SelectedProvider().String(),
			workingProvs,
			item.CreatedAt(),
			item.UpdatedAt(),
		)
		if err != nil {
			return fmt.Errorf("save media item: %w", err)
		}

		// Save seasons
		for _, season := range item.Seasons() {
			seasonQuery := `
				INSERT INTO media_seasons (media_id, season_number, name, episode_count, created_at)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (media_id, season_number) DO UPDATE SET
					name = EXCLUDED.name,
					episode_count = EXCLUDED.episode_count`

			_, err := tx.Exec(ctx, seasonQuery,
				item.ID().String(),
				season.Number().Int(),
				season.Name(),
				season.EpisodeCount(),
				time.Now(),
			)
			if err != nil {
				return fmt.Errorf("save season: %w", err)
			}
		}

		// Save episodes
		for _, episode := range item.Episodes() {
			episodeQuery := `
				INSERT INTO media_episodes (id, media_id, stream_id, title, season, number, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
				ON CONFLICT (id) DO UPDATE SET
					stream_id = EXCLUDED.stream_id,
					title = EXCLUDED.title,
					season = EXCLUDED.season,
					number = EXCLUDED.number`

			_, err := tx.Exec(ctx, episodeQuery,
				episode.ID().String(),
				item.ID().String(),
				episode.StreamID(),
				episode.Title(),
				episode.Season().Int(),
				episode.Number().Int(),
				time.Now(),
			)
			if err != nil {
				return fmt.Errorf("save episode: %w", err)
			}
		}

		return nil
	})
}

func (r *PostgresMediaRepo) FindByID(ctx context.Context, id shared.MediaID) (*media.MediaItem, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, tmdb_id, title, original_title, year, media_type, poster_url, backdrop_url, overview, genres, selected_provider, working_providers, created_at, updated_at
		FROM media_items WHERE id = $1`, id.String())

	var (
		rawID, rawTitle, rawOriginalTitle, rawYear, rawMediaType, rawPosterURL, rawBackdropURL, rawOverview string
		tmdbID                                                                                          int
		rawSelectedProvider, rawWorkingProviders                                                         string
		rawGenres                                                                                        string
		createdAt, updatedAt                                                                             time.Time
	)
	if err := row.Scan(&rawID, &tmdbID, &rawTitle, &rawOriginalTitle, &rawYear, &rawMediaType, &rawPosterURL, &rawBackdropURL, &rawOverview, &rawGenres, &rawSelectedProvider, &rawWorkingProviders, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, shared.ErrNotFound
		}
		return nil, fmt.Errorf("find media item: %w", err)
	}

	// Parse genres and working providers
	genres := parseStringArray(rawGenres)
	workingProviders := parseProviderIDs(rawWorkingProviders)

	item := media.Reconstitute(
		shared.MediaID(rawID),
		tmdbID,
		rawTitle,
		rawOriginalTitle,
		rawYear,
		shared.MediaType(rawMediaType),
		rawPosterURL,
		rawBackdropURL,
		rawOverview,
		genres,
		shared.ProviderID(rawSelectedProvider),
		workingProviders,
		nil, // seasons - would be loaded separately
		nil, // episodes - would be loaded separately
		createdAt,
		updatedAt,
	)

	// Load seasons
	seasons, err := r.findSeasons(ctx, item.ID())
	if err != nil {
		return nil, fmt.Errorf("find seasons: %w", err)
	}
	item.SetSeasons(seasons)

	// Load episodes
	episodes, err := r.findEpisodes(ctx, item.ID())
	if err != nil {
		return nil, fmt.Errorf("find episodes: %w", err)
	}
	item.SetEpisodes(episodes)

	return item, nil
}

func (r *PostgresMediaRepo) FindByTMDBID(ctx context.Context, mediaType shared.MediaType, tmdbID int) (*media.MediaItem, error) {
	id := shared.MediaID(fmt.Sprintf("%s:%d", mediaType, tmdbID))
	return r.FindByID(ctx, id)
}

func (r *PostgresMediaRepo) FindAll(ctx context.Context, mediaType shared.MediaType) ([]*media.MediaItem, error) {
	query := `SELECT id FROM media_items`
	args := []interface{}{}
	if mediaType != "" {
		query += ` WHERE media_type = $1`
		args = append(args, mediaType)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("find all media: %w", err)
	}
	defer rows.Close()

	var items []*media.MediaItem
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

func (r *PostgresMediaRepo) FindByType(ctx context.Context, mediaType shared.MediaType) ([]*media.MediaItem, error) {
	return r.FindAll(ctx, mediaType)
}

func (r *PostgresMediaRepo) Delete(ctx context.Context, id shared.MediaID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM media_items WHERE id = $1`, id.String())
	if err != nil {
		return fmt.Errorf("delete media item: %w", err)
	}
	return nil
}

func (r *PostgresMediaRepo) findSeasons(ctx context.Context, mediaID shared.MediaID) ([]*media.Season, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT season_number, name, episode_count FROM media_seasons WHERE media_id = $1 ORDER BY season_number`, mediaID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var seasons []*media.Season
	for rows.Next() {
		var num int
		var name string
		var count int
		if err := rows.Scan(&num, &name, &count); err != nil {
			return nil, err
		}
		seasons = append(seasons, media.NewSeason(shared.SeasonNumber(num), name, count, nil))
	}
	return seasons, rows.Err()
}

func (r *PostgresMediaRepo) findEpisodes(ctx context.Context, mediaID shared.MediaID) ([]*media.Episode, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, stream_id, title, season, number FROM media_episodes WHERE media_id = $1 ORDER BY season, number`, mediaID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var episodes []*media.Episode
	for rows.Next() {
		var id, streamID, title string
		var season, number int
		if err := rows.Scan(&id, &streamID, &title, &season, &number); err != nil {
			return nil, err
		}
		episodes = append(episodes, media.NewEpisode(id, streamID, title, shared.SeasonNumber(season), shared.EpisodeNumber(number)))
	}
	return episodes, rows.Err()
}

