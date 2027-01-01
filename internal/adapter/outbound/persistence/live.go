package persistence

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"anthology-dav/internal/domain/live"
	"anthology-dav/internal/domain/shared"
)

// Compile-time check
var _ live.ChannelRepository = (*PostgresLiveRepo)(nil)

// PostgresLiveRepo implements live.ChannelRepository.
type PostgresLiveRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresLiveRepo(pool *pgxpool.Pool) *PostgresLiveRepo {
	return &PostgresLiveRepo{pool: pool}
}

func (r *PostgresLiveRepo) Save(ctx context.Context, ch *live.Channel) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		query := `
			INSERT INTO live_channels (id, name, group_name, logo, tvg_id, tvg_name, tvg_logo, tvg_shift, tvg_chno, tvc_guide, categories, enabled, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				group_name = EXCLUDED.group_name,
				logo = EXCLUDED.logo,
				tvg_id = EXCLUDED.tvg_id,
				tvg_name = EXCLUDED.tvg_name,
				tvg_logo = EXCLUDED.tvg_logo,
				tvg_shift = EXCLUDED.tvg_shift,
				tvg_chno = EXCLUDED.tvg_chno,
				tvc_guide = EXCLUDED.tvc_guide,
				categories = EXCLUDED.categories,
				enabled = EXCLUDED.enabled,
				updated_at = EXCLUDED.updated_at`

		categories := strings.Join(ch.Categories(), ",")

		_, err := tx.Exec(ctx, query,
			ch.ID(),
			ch.Name(),
			ch.Group(),
			ch.Logo(),
			ch.TVGID(),
			ch.TVGName(),
			ch.TVGLogo(),
			ch.TVGShift(),
			ch.TVGChno(),
			ch.TVCGuide(),
			categories,
			ch.Enabled(),
			ch.CreatedAt(),
			ch.UpdatedAt(),
		)
		if err != nil {
			return fmt.Errorf("save channel: %w", err)
		}

		// Save sources
		for _, source := range ch.Sources() {
			sourceQuery := `
				INSERT INTO channel_sources (id, channel_id, name, url, quality, priority, enabled, headers, requires_auth, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
				ON CONFLICT (id) DO UPDATE SET
					name = EXCLUDED.name,
					url = EXCLUDED.url,
					quality = EXCLUDED.quality,
					priority = EXCLUDED.priority,
					enabled = EXCLUDED.enabled,
					headers = EXCLUDED.headers,
					requires_auth = EXCLUDED.requires_auth`

			headers := ""
			for k, v := range source.Headers() {
				headers += fmt.Sprintf("%s:%s;", k, v)
			}

			_, err := tx.Exec(ctx, sourceQuery,
				source.ID(),
				ch.ID(),
				source.Name(),
				source.URL().String(),
				source.Quality().String(),
				source.Priority(),
				source.Enabled(),
				headers,
				source.RequiresAuth(),
				time.Now(),
			)
			if err != nil {
				return fmt.Errorf("save channel source: %w", err)
			}
		}

		return nil
	})
}

func (r *PostgresLiveRepo) FindByID(ctx context.Context, id string) (*live.Channel, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, name, group_name, logo, tvg_id, tvg_name, tvg_logo, tvg_shift, tvg_chno, tvc_guide, categories, enabled, created_at, updated_at
		FROM live_channels WHERE id = $1`, id)

	var (
		rawID, rawName, rawGroup, rawLogo, rawTvgID, rawTvgName, rawTvgLogo, rawTvgShift, rawTvgChno, rawTvcGuide, rawCategories string
		enabled                                                                                                                 bool
		createdAt, updatedAt                                                                                                     time.Time
	)
	if err := row.Scan(&rawID, &rawName, &rawGroup, &rawLogo, &rawTvgID, &rawTvgName, &rawTvgLogo, &rawTvgShift, &rawTvgChno, &rawTvcGuide, &rawCategories, &enabled, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, shared.ErrNotFound
		}
		return nil, fmt.Errorf("find channel: %w", err)
	}

	categories := parseStringArray(rawCategories)
	ch := live.Reconstitute(
		rawID, rawName, rawGroup, rawLogo,
		rawTvgID, rawTvgName, rawTvgLogo, rawTvgShift, rawTvgChno, rawTvcGuide,
		categories, enabled, nil, createdAt, updatedAt,
	)

	// Load sources
	sources, err := r.findSources(ctx, ch.ID())
	if err != nil {
		return nil, fmt.Errorf("find sources: %w", err)
	}
	for _, s := range sources {
		ch.AddSource(s)
	}

	return ch, nil
}

func (r *PostgresLiveRepo) FindAll(ctx context.Context) ([]*live.Channel, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM live_channels ORDER BY group_name, name`)
	if err != nil {
		return nil, fmt.Errorf("find all channels: %w", err)
	}
	defer rows.Close()

	var channels []*live.Channel
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ch, err := r.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func (r *PostgresLiveRepo) FindEnabled(ctx context.Context) ([]*live.Channel, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM live_channels WHERE enabled = true ORDER BY group_name, name`)
	if err != nil {
		return nil, fmt.Errorf("find enabled channels: %w", err)
	}
	defer rows.Close()

	var channels []*live.Channel
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ch, err := r.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func (r *PostgresLiveRepo) FindByGroup(ctx context.Context, group string) ([]*live.Channel, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM live_channels WHERE group_name = $1 ORDER BY name`, group)
	if err != nil {
		return nil, fmt.Errorf("find channels by group: %w", err)
	}
	defer rows.Close()

	var channels []*live.Channel
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ch, err := r.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func (r *PostgresLiveRepo) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM live_channels WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete channel: %w", err)
	}
	return nil
}

func (r *PostgresLiveRepo) findSources(ctx context.Context, channelID string) ([]*live.ChannelSource, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, channel_id, name, url, quality, priority, enabled, headers, requires_auth
		FROM channel_sources WHERE channel_id = $1 ORDER BY priority DESC`, channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sources []*live.ChannelSource
	for rows.Next() {
		var id, chID, name, rawURL, rawQuality, rawHeaders string
		var priority int
		var enabled, requiresAuth bool
		if err := rows.Scan(&id, &chID, &name, &rawURL, &rawQuality, &priority, &enabled, &rawHeaders, &requiresAuth); err != nil {
			return nil, err
		}

		url, _ := shared.ParseStreamURL(rawURL)
		quality := shared.Quality(rawQuality)

		source := live.NewChannelSource(name, url, quality, priority)
		if source == nil {
			continue
		}
		// Note: would need to set fields via Reconstitute or add setters

		sources = append(sources, source)
	}
	return sources, rows.Err()
}

