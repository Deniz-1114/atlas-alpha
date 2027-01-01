package library

import (
	"context"
	"fmt"

	"anthology-dav/internal/application/core"
	"anthology-dav/internal/domain/library"
	"anthology-dav/internal/domain/shared"
)

// GetLibraryItemQuery retrieves a library item by ID.
type GetLibraryItemQuery struct {
	ID string
}

// GetLibraryItemHandler handles GetLibraryItemQuery.
type GetLibraryItemHandler struct {
	repo library.LibraryRepository
}

func NewGetLibraryItemHandler(repo library.LibraryRepository) *GetLibraryItemHandler {
	return &GetLibraryItemHandler{repo: repo}
}

func (h *GetLibraryItemHandler) Handle(ctx context.Context, q GetLibraryItemQuery) (LibraryItemDTO, error) {
	id := shared.MediaID(q.ID)
	if id == "" {
		return LibraryItemDTO{}, fmt.Errorf("get library item: %w", shared.ErrInvalidInput)
	}

	item, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return LibraryItemDTO{}, fmt.Errorf("get library item: %w", err)
	}

	return toLibraryItemDTO(item), nil
}

// LibraryItemDTO is the read-model output for library items.
type LibraryItemDTO struct {
	ID               string              `json:"id"`
	TMDBID           int                 `json:"tmdb_id"`
	Title            string              `json:"title"`
	OriginalTitle    string              `json:"original_title"`
	Year             string              `json:"year"`
	MediaType        shared.MediaType    `json:"media_type"`
	PosterURL        string              `json:"poster_url"`
	BackdropURL      string              `json:"backdrop_url"`
	Overview         string              `json:"overview"`
	SelectedProvider string              `json:"selected_provider"`
	WorkingProviders []string            `json:"working_providers"`
	Seasons          []LibrarySeasonDTO  `json:"seasons"`
	AddedAt          string              `json:"added_at"`
}

type LibrarySeasonDTO struct {
	SeasonNumber int `json:"season_number"`
	EpisodeCount int `json:"episode_count"`
}

// ListLibraryQuery lists library items with optional filtering.
type ListLibraryQuery struct {
	MediaType string
}

// ListLibraryHandler handles ListLibraryQuery.
type ListLibraryHandler struct {
	repo library.LibraryRepository
}

func NewListLibraryHandler(repo library.LibraryRepository) *ListLibraryHandler {
	return &ListLibraryHandler{repo: repo}
}

func (h *ListLibraryHandler) Handle(ctx context.Context, q ListLibraryQuery) ([]LibraryItemDTO, error) {
	var mediaType shared.MediaType
	if q.MediaType != "" {
		mediaType = shared.MediaType(q.MediaType)
	}

	items, err := h.repo.FindByType(ctx, mediaType)
	if err != nil {
		return nil, fmt.Errorf("list library: %w", err)
	}

	dtos := make([]LibraryItemDTO, len(items))
	for i, item := range items {
		dtos[i] = toLibraryItemDTO(item)
	}
	return dtos, nil
}

// GetWatchlistQuery retrieves all watchlist items.
type GetWatchlistQuery struct {
	ProviderID string
}

// GetWatchlistHandler handles GetWatchlistQuery.
type GetWatchlistHandler struct {
	repo library.WatchlistRepository
}

func NewGetWatchlistHandler(repo library.WatchlistRepository) *GetWatchlistHandler {
	return &GetWatchlistHandler{repo: repo}
}

func (h *GetWatchlistHandler) Handle(ctx context.Context, q GetWatchlistQuery) ([]WatchlistItemDTO, error) {
	var items []*library.WatchlistItem
	var err error

	if q.ProviderID != "" {
		items, err = h.repo.FindByProvider(ctx, shared.ProviderID(q.ProviderID))
	} else {
		items, err = h.repo.FindAll(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("get watchlist: %w", err)
	}

	dtos := make([]WatchlistItemDTO, len(items))
	for i, item := range items {
		dtos[i] = WatchlistItemDTO{
			ID:          item.ID(),
			Query:       item.Query(),
			ProviderID:  item.ProviderID().String(),
			CreatedAt:   item.CreatedAt().Format("2006-01-02T15:04:05Z07:00"),
		}
	}
	return dtos, nil
}

// WatchlistItemDTO is the read-model output for watchlist items.
type WatchlistItemDTO struct {
	ID         string         `json:"id"`
	Query      string         `json:"query"`
	ProviderID string         `json:"provider_id"`
	CreatedAt  string         `json:"created_at"`
}

func toLibraryItemDTO(item *library.LibraryItem) LibraryItemDTO {
	seasons := make([]LibrarySeasonDTO, len(item.Seasons()))
	for i, s := range item.Seasons() {
		seasons[i] = LibrarySeasonDTO{
			SeasonNumber: s.SeasonNumber(),
			EpisodeCount: s.EpisodeCount(),
		}
	}

	workingProvs := make([]string, len(item.WorkingProviders()))
	for i, p := range item.WorkingProviders() {
		workingProvs[i] = p.String()
	}

	return LibraryItemDTO{
		ID:               item.ID().String(),
		TMDBID:           item.TMDBID(),
		Title:            item.Title(),
		OriginalTitle:    item.OriginalTitle(),
		Year:             item.Year(),
		MediaType:        item.MediaType(),
		PosterURL:        item.PosterURL(),
		BackdropURL:      item.BackdropURL(),
		Overview:         item.Overview(),
		SelectedProvider: item.SelectedProvider().String(),
		WorkingProviders: workingProvs,
		Seasons:          seasons,
		AddedAt:          item.AddedAt().Format("2006-01-02T15:04:05Z07:00"),
	}
}

// Compile-time interface checks
var _ core.QueryHandler[GetLibraryItemQuery, LibraryItemDTO] = (*GetLibraryItemHandler)(nil)
var _ core.QueryHandler[ListLibraryQuery, []LibraryItemDTO] = (*ListLibraryHandler)(nil)
var _ core.QueryHandler[GetWatchlistQuery, []WatchlistItemDTO] = (*GetWatchlistHandler)(nil)