package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"anthology-dav/internal/domain/provider"
	"anthology-dav/internal/domain/shared"
)

// Compile-time check
var _ provider.ProviderRepository = (*PostgresProviderRepo)(nil)

// PostgresProviderRepo implements provider.ProviderRepository.
type PostgresProviderRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresProviderRepo(pool *pgxpool.Pool) *PostgresProviderRepo {
	return &PostgresProviderRepo{pool: pool}
}

func (r *PostgresProviderRepo) Save(ctx context.Context, p *provider.Provider) error {
	query := `
		INSERT INTO providers (id, name, base_url, enabled, priority, categories, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			base_url = EXCLUDED.base_url,
			enabled = EXCLUDED.enabled,
			priority = EXCLUDED.priority,
			categories = EXCLUDED.categories,
			updated_at = EXCLUDED.updated_at`

	_, err := r.pool.Exec(ctx, query,
		p.ID().String(),
		p.Name(),
		p.BaseURL(),
		p.Enabled(),
		p.Priority(),
		p.Categories(),
		p.CreatedAt(),
		p.UpdatedAt(),
	)
	if err != nil {
		return fmt.Errorf("save provider: %w", err)
	}
	return nil
}

func (r *PostgresProviderRepo) FindByID(ctx context.Context, id shared.ProviderID) (*provider.Provider, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, name, base_url, enabled, priority, categories, created_at, updated_at
		FROM providers WHERE id = $1`, id.String())

	var (
		rawID, rawName, rawBaseURL string
		categories                 []string
		enabled                    bool
		priority                   int
		createdAt, updatedAt       time.Time
	)
	if err := row.Scan(&rawID, &rawName, &rawBaseURL, &enabled, &priority, &categories, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, shared.ErrNotFound
		}
		return nil, fmt.Errorf("find provider: %w", err)
	}

	return provider.Reconstitute(
		shared.ProviderID(rawID),
		rawName,
		rawBaseURL,
		enabled,
		priority,
		categories,
		createdAt,
		updatedAt,
	), nil
}

func (r *PostgresProviderRepo) FindAll(ctx context.Context) ([]*provider.Provider, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM providers ORDER BY priority DESC, name`)
	if err != nil {
		return nil, fmt.Errorf("find all providers: %w", err)
	}
	defer rows.Close()

	var providers []*provider.Provider
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		p, err := r.FindByID(ctx, shared.ProviderID(id))
		if err != nil {
			return nil, err
		}
		providers = append(providers, p)
	}
	return providers, rows.Err()
}

func (r *PostgresProviderRepo) FindEnabled(ctx context.Context) ([]*provider.Provider, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM providers WHERE enabled = true ORDER BY priority DESC, name`)
	if err != nil {
		return nil, fmt.Errorf("find enabled providers: %w", err)
	}
	defer rows.Close()

	var providers []*provider.Provider
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		p, err := r.FindByID(ctx, shared.ProviderID(id))
		if err != nil {
			return nil, err
		}
		providers = append(providers, p)
	}
	return providers, rows.Err()
}

func (r *PostgresProviderRepo) Delete(ctx context.Context, id shared.ProviderID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM providers WHERE id = $1`, id.String())
	if err != nil {
		return fmt.Errorf("delete provider: %w", err)
	}
	return nil
}

