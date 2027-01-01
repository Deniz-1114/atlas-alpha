package media

import (
	"context"
	"fmt"

	"anthology-dav/internal/application/core"
	"anthology-dav/internal/domain/media"
	"anthology-dav/internal/domain/provider"
	"anthology-dav/internal/domain/shared"
	appProvider "anthology-dav/internal/application/provider"
)

// GetMediaQuery retrieves a media item by ID.
type GetMediaQuery struct {
	ID string
}

// GetMediaHandler handles GetMediaQuery.
type GetMediaHandler struct {
	repo MediaRepository
}

func NewGetMediaHandler(repo MediaRepository) *GetMediaHandler {
	return &GetMediaHandler{repo: repo}
}

func (h *GetMediaHandler) Handle(ctx context.Context, q GetMediaQuery) (MediaDTO, error) {
	id := shared.MediaID(q.ID)
	if id == "" {
		return MediaDTO{}, fmt.Errorf("get media: %w", shared.ErrInvalidInput)
	}

	item, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return MediaDTO{}, fmt.Errorf("get media: %w", err)
	}

	return toMediaDTO(item), nil
}

// ListMediaQuery lists media items with optional filtering.
type ListMediaQuery struct {
	MediaType string
	Page      int
	PageSize  int
}

// ListMediaHandler handles ListMediaQuery.
type ListMediaHandler struct {
	repo MediaRepository
}

func NewListMediaHandler(repo MediaRepository) *ListMediaHandler {
	return &ListMediaHandler{repo: repo}
}

func (h *ListMediaHandler) Handle(ctx context.Context, q ListMediaQuery) (SearchResult, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 || q.PageSize > 100 {
		q.PageSize = 20
	}

	var mediaType shared.MediaType
	if q.MediaType != "" {
		mediaType = shared.MediaType(q.MediaType)
	}

	items, err := h.repo.FindByType(ctx, mediaType)
	if err != nil {
		return SearchResult{}, fmt.Errorf("list media: %w", err)
	}

	// Convert to DTOs
	dtos := make([]MediaDTO, len(items))
	for i, item := range items {
		dtos[i] = toMediaDTO(item)
	}

	// Paginate
	start := (q.Page - 1) * q.PageSize
	end := start + q.PageSize
	if start > len(dtos) {
		dtos = []MediaDTO{}
	} else if end > len(dtos) {
		dtos = dtos[start:]
	} else {
		dtos = dtos[start:end]
	}

	return SearchResult{
		Items:    dtos,
		Total:    len(items),
		Page:     q.Page,
		PageSize: q.PageSize,
	}, nil
}

// SearchMediaQuery searches for media items.
type SearchMediaQuery struct {
	Query     string
	Provider  string
	MediaType string
	Page      int
	PageSize  int
}

// SearchMediaHandler handles SearchMediaQuery.
type SearchMediaHandler struct {
	providers map[string]Searcher
}

func NewSearchMediaHandler(providers map[string]Searcher) *SearchMediaHandler {
	return &SearchMediaHandler{providers: providers}
}

func (h *SearchMediaHandler) Handle(ctx context.Context, q SearchMediaQuery) (SearchResult, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 || q.PageSize > 100 {
		q.PageSize = 20
	}

	var results []*provider.MediaItem
	var err error

	if q.Provider != "" {
		if searcher, ok := h.providers[q.Provider]; ok {
			results, err = searcher.Search(ctx, q.Query)
		} else {
			err = fmt.Errorf("provider not found: %s", q.Provider)
		}
	} else {
		// Search across all providers
		for _, searcher := range h.providers {
			r, e := searcher.Search(ctx, q.Query)
			if e == nil {
				results = append(results, r...)
			}
		}
	}

	if err != nil {
		return SearchResult{}, fmt.Errorf("search media: %w", err)
	}

	dtos := make([]MediaDTO, len(results))
	for i, r := range results {
		dtos[i] = providerToMediaDTO(r)
	}

	// Paginate
	start := (q.Page - 1) * q.PageSize
	end := start + q.PageSize
	if start > len(dtos) {
		dtos = []MediaDTO{}
	} else if end > len(dtos) {
		dtos = dtos[start:]
	} else {
		dtos = dtos[start:end]
	}

	return SearchResult{
		Items:    dtos,
		Total:    len(results),
		Page:     q.Page,
		PageSize: q.PageSize,
	}, nil
}

// GetMediaSourcesQuery gets available stream sources for a media item.
type GetMediaSourcesQuery struct {
	TMDBID    int
	Title     string
	Year      string
	MediaType shared.MediaType
	Season    int
	Episode   int
}

// GetMediaSourcesHandler handles GetMediaSourcesQuery.
type GetMediaSourcesHandler struct {
	resolver StreamResolver
	prober   StreamProber
}

func NewGetMediaSourcesHandler(resolver StreamResolver, prober StreamProber) *GetMediaSourcesHandler {
	return &GetMediaSourcesHandler{resolver: resolver, prober: prober}
}

func (h *GetMediaSourcesHandler) Handle(ctx context.Context, q GetMediaSourcesQuery) ([]appProvider.ProviderStreamSource, error) {
	// This would typically use the multi-resolver to discover sources
	// For now, return empty - implementation depends on stream resolver integration
	return nil, fmt.Errorf("not implemented")
}

// toMediaDTO converts a domain media item to DTO.
func toMediaDTO(item *media.MediaItem) MediaDTO {
	seasons := make([]SeasonDTO, len(item.Seasons()))
	for i, s := range item.Seasons() {
		eps := make([]EpisodeDTO, len(s.Episodes()))
		for j, ep := range s.Episodes() {
			subs := make([]MediaSubtitleDTO, len(ep.Subtitles()))
			for k, sub := range ep.Subtitles() {
				subs[k] = MediaSubtitleDTO{
					ID:       sub.ID(),
					Language: sub.Language(),
					Label:    sub.Label(),
					Format:   sub.Format(),
					URL:      sub.URL(),
				}
			}
			eps[j] = EpisodeDTO{
				ID:        ep.ID().String(),
				StreamID:  ep.StreamID(),
				Title:     ep.Title(),
				Season:    ep.Season().String(),
				Number:    ep.Number().String(),
				Subtitles: subs,
			}
		}
		seasons[i] = SeasonDTO{
			Number:       s.Number().String(),
			Name:         s.Name(),
			EpisodeCount: s.EpisodeCount(),
			Episodes:     eps,
		}
	}

	episodes := make([]EpisodeDTO, len(item.Episodes()))
	for i, ep := range item.Episodes() {
		subs := make([]MediaSubtitleDTO, len(ep.Subtitles()))
		for j, sub := range ep.Subtitles() {
			subs[j] = MediaSubtitleDTO{
				ID:       sub.ID(),
				Language: sub.Language(),
				Label:    sub.Label(),
				Format:   sub.Format(),
				URL:      sub.URL(),
			}
		}
		episodes[i] = EpisodeDTO{
			ID:        ep.ID().String(),
			StreamID:  ep.StreamID(),
			Title:     ep.Title(),
			Season:    ep.Season().String(),
			Number:    ep.Number().String(),
			Subtitles: subs,
		}
	}

	workingProvs := make([]string, len(item.WorkingProviders()))
	for i, p := range item.WorkingProviders() {
		workingProvs[i] = p.String()
	}

	return MediaDTO{
		ID:               item.ID().String(),
		TMDBID:           item.TMDBID(),
		Title:            item.Title(),
		OriginalTitle:    item.OriginalTitle(),
		Year:             item.Year(),
		MediaType:        item.MediaType(),
		PosterURL:        item.PosterURL(),
		BackdropURL:      item.BackdropURL(),
		Overview:         item.Overview(),
		Genres:           item.Genres(),
		SelectedProvider: item.SelectedProvider().String(),
		WorkingProviders: workingProvs,
		Seasons:          seasons,
		Episodes:         episodes,
		CreatedAt:        item.CreatedAt().Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        item.UpdatedAt().Format("2006-01-02T15:04:05Z07:00"),
		ProviderID:       item.SelectedProvider().String(),
	}
}

func providerToMediaDTO(item *provider.MediaItem) MediaDTO {
	return MediaDTO{
		ID:        item.ID().String(),
		Title:     item.Title(),
		Year:      item.Year(),
		MediaType: item.MediaType(),
		ProviderID: item.ProviderID().String(),
	}
}

// Compile-time interface checks
var _ core.QueryHandler[GetMediaQuery, MediaDTO] = (*GetMediaHandler)(nil)
var _ core.QueryHandler[ListMediaQuery, SearchResult] = (*ListMediaHandler)(nil)
var _ core.QueryHandler[SearchMediaQuery, SearchResult] = (*SearchMediaHandler)(nil)
var _ core.QueryHandler[GetMediaSourcesQuery, []appProvider.ProviderStreamSource] = (*GetMediaSourcesHandler)(nil)
