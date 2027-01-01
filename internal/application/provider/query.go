package provider

import (
	"context"
	"fmt"

	"anthology-dav/internal/domain/provider"
	"anthology-dav/internal/domain/shared"
)

// GetProviderQuery retrieves a provider by ID.
type GetProviderQuery struct {
	ID string
}

// GetProviderHandler handles GetProviderQuery.
type GetProviderHandler struct {
	repo ProviderRepository
}

func NewGetProviderHandler(repo ProviderRepository) *GetProviderHandler {
	return &GetProviderHandler{repo: repo}
}

func (h *GetProviderHandler) Handle(ctx context.Context, q GetProviderQuery) (ProviderDTO, error) {
	id := shared.ProviderID(q.ID)
	if id.IsEmpty() {
		return ProviderDTO{}, fmt.Errorf("get provider: %w", shared.ErrInvalidInput)
	}

	p, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return ProviderDTO{}, fmt.Errorf("get provider: %w", err)
	}

	return toProviderDTO(p), nil
}

// ListProvidersQuery lists all providers.
type ListProvidersQuery struct {
	EnabledOnly bool
}

// ListProvidersHandler handles ListProvidersQuery.
type ListProvidersHandler struct {
	repo ProviderRepository
}

func NewListProvidersHandler(repo ProviderRepository) *ListProvidersHandler {
	return &ListProvidersHandler{repo: repo}
}

func (h *ListProvidersHandler) Handle(ctx context.Context, q ListProvidersQuery) ([]ProviderDTO, error) {
	var providers []*provider.Provider
	var err error

	if q.EnabledOnly {
		providers, err = h.repo.FindEnabled(ctx)
	} else {
		providers, err = h.repo.FindAll(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("list providers: %w", err)
	}

	dtos := make([]ProviderDTO, len(providers))
	for i, p := range providers {
		dtos[i] = toProviderDTO(p)
	}
	return dtos, nil
}

// GetProviderCatalogQuery gets the catalog from a provider.
type GetProviderCatalogQuery struct {
	ProviderID string
	Page       int
}

// GetProviderCatalogHandler handles GetProviderCatalogQuery.
type GetProviderCatalogHandler struct {
	providers map[string]ProviderInterface
}

func NewGetProviderCatalogHandler(providers map[string]ProviderInterface) *GetProviderCatalogHandler {
	return &GetProviderCatalogHandler{providers: providers}
}

func (h *GetProviderCatalogHandler) Handle(ctx context.Context, q GetProviderCatalogQuery) (CatalogResult, error) {
	if q.Page <= 0 {
		q.Page = 1
	}

	provID := shared.ProviderID(q.ProviderID)
	p, ok := h.providers[provID.String()]
	if !ok {
		return CatalogResult{}, fmt.Errorf("provider not found: %s", q.ProviderID)
	}

	items, err := p.GetCatalog(ctx, q.Page)
	if err != nil {
		return CatalogResult{}, fmt.Errorf("get catalog: %w", err)
	}

	dtos := make([]MediaItemDTO, len(items))
	for i, item := range items {
		dtos[i] = MediaItemDTO{
			ID:         item.ID().String(),
			Title:      item.Title(),
			Year:       item.Year(),
			MediaType:  item.MediaType(),
			PosterURL:  item.PosterURL(),
			ProviderID: item.ProviderID().String(),
		}
	}

	return CatalogResult{
		Items:      dtos,
		Total:      len(items),
		Page:       q.Page,
		PageSize:   len(items),
		ProviderID: q.ProviderID,
	}, nil
}

// SearchProviderQuery searches a provider's catalog.
type SearchProviderQuery struct {
	ProviderID string
	Query      string
}

// SearchProviderHandler handles SearchProviderQuery.
type SearchProviderHandler struct {
	providers map[string]ProviderInterface
}

func NewSearchProviderHandler(providers map[string]ProviderInterface) *SearchProviderHandler {
	return &SearchProviderHandler{providers: providers}
}

func (h *SearchProviderHandler) Handle(ctx context.Context, q SearchProviderQuery) (CatalogResult, error) {
	provID := shared.ProviderID(q.ProviderID)
	p, ok := h.providers[provID.String()]
	if !ok {
		return CatalogResult{}, fmt.Errorf("provider not found: %s", q.ProviderID)
	}

	items, err := p.Search(ctx, q.Query)
	if err != nil {
		return CatalogResult{}, fmt.Errorf("search: %w", err)
	}

	dtos := make([]MediaItemDTO, len(items))
	for i, item := range items {
		dtos[i] = MediaItemDTO{
			ID:         item.ID().String(),
			Title:      item.Title(),
			Year:       item.Year(),
			MediaType:  item.MediaType(),
			PosterURL:  item.PosterURL(),
			ProviderID: item.ProviderID().String(),
		}
	}

	return CatalogResult{
		Items:      dtos,
		Total:      len(items),
		Page:       1,
		PageSize:   len(items),
		ProviderID: q.ProviderID,
	}, nil
}

// GetProviderDetailsQuery gets details for a media item from a provider.
type GetProviderDetailsQuery struct {
	ProviderID string
	MediaID    string
}

// GetProviderDetailsHandler handles GetProviderDetailsQuery.
type GetProviderDetailsHandler struct {
	providers map[string]ProviderInterface
}

func NewGetProviderDetailsHandler(providers map[string]ProviderInterface) *GetProviderDetailsHandler {
	return &GetProviderDetailsHandler{providers: providers}
}

func (h *GetProviderDetailsHandler) Handle(ctx context.Context, q GetProviderDetailsQuery) (*MediaDetail, error) {
	provID := shared.ProviderID(q.ProviderID)
	p, ok := h.providers[provID.String()]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", q.ProviderID)
	}

	detail, err := p.GetDetails(ctx, q.MediaID)
	if err != nil {
		return nil, fmt.Errorf("get details: %w", err)
	}

	return toMediaDetailDTO(detail), nil
}

// GetProviderEpisodesQuery gets episodes for a series from a provider.
type GetProviderEpisodesQuery struct {
	ProviderID string
	MediaID    string
	Season     int
}

// GetProviderEpisodesHandler handles GetProviderEpisodesQuery.
type GetProviderEpisodesHandler struct {
	providers map[string]ProviderInterface
}

func NewGetProviderEpisodesHandler(providers map[string]ProviderInterface) *GetProviderEpisodesHandler {
	return &GetProviderEpisodesHandler{providers: providers}
}

func (h *GetProviderEpisodesHandler) Handle(ctx context.Context, q GetProviderEpisodesQuery) ([]*ProviderEpisodeDTO, error) {
	provID := shared.ProviderID(q.ProviderID)
	p, ok := h.providers[provID.String()]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", q.ProviderID)
	}

	episodes, err := p.GetEpisodes(ctx, q.MediaID, q.Season)
	if err != nil {
		return nil, fmt.Errorf("get episodes: %w", err)
	}

	return toProviderEpisodeDTOs(episodes), nil
}

// ResolveProviderStreamQuery resolves a stream from a provider.
type ResolveProviderStreamQuery struct {
	ProviderID string
	StreamID   string
}

// ResolveProviderStreamHandler handles ResolveProviderStreamQuery.
type ResolveProviderStreamHandler struct {
	providers map[string]ProviderInterface
}

func NewResolveProviderStreamHandler(providers map[string]ProviderInterface) *ResolveProviderStreamHandler {
	return &ResolveProviderStreamHandler{providers: providers}
}

func (h *ResolveProviderStreamHandler) Handle(ctx context.Context, q ResolveProviderStreamQuery) (*ProviderStreamResultDTO, error) {
	provID := shared.ProviderID(q.ProviderID)
	p, ok := h.providers[provID.String()]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", q.ProviderID)
	}

	result, err := p.ResolveStream(ctx, q.StreamID)
	if err != nil {
		return nil, fmt.Errorf("resolve stream: %w", err)
	}

	return toProviderStreamResultDTO(result), nil
}

// toProviderDTO converts a domain provider to DTO.
func toProviderDTO(p *provider.Provider) ProviderDTO {
	return ProviderDTO{
		ID:          p.ID().String(),
		Name:        p.Name(),
		BaseURL:     p.BaseURL(),
		Enabled:     p.Enabled(),
		Priority:    p.Priority(),
		Categories:  p.Categories(),
		CreatedAt:   p.CreatedAt().Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   p.UpdatedAt().Format("2006-01-02T15:04:05Z07:00"),
	}
}

// toProviderEpisodeDTOs converts domain episodes to DTOs.
func toProviderEpisodeDTOs(episodes []*provider.Episode) []*ProviderEpisodeDTO {
	dtos := make([]*ProviderEpisodeDTO, len(episodes))
	for i, ep := range episodes {
		subs := make([]ProviderSubtitleDTO, len(ep.Subtitles))
		for j, sub := range ep.Subtitles {
			subs[j] = ProviderSubtitleDTO{
				ID:       sub.ID,
				Language: sub.Language,
				Label:    sub.Label,
				Format:   sub.Format,
				URL:      sub.URL,
			}
		}
		dtos[i] = &ProviderEpisodeDTO{
			ID:        ep.ID.String(),
			StreamID:  ep.StreamID,
			Title:     ep.Title,
			Season:    ep.Season.String(),
			Number:    ep.Number.String(),
			Subtitles: subs,
		}
	}
	return dtos
}

// toMediaDetailDTO converts a domain media detail to DTO.
func toMediaDetailDTO(detail *provider.MediaDetail) *MediaDetail {
	seasons := make([]ProviderSeasonDTO, len(detail.Seasons))
	for i, s := range detail.Seasons {
		eps := make([]ProviderEpisodeDTO, len(s.Episodes))
		for j, ep := range s.Episodes {
			subs := make([]ProviderSubtitleDTO, len(ep.Subtitles))
			for k, sub := range ep.Subtitles {
				subs[k] = ProviderSubtitleDTO{
					ID:       sub.ID,
					Language: sub.Language,
					Label:    sub.Label,
					Format:   sub.Format,
					URL:      sub.URL,
				}
			}
			eps[j] = ProviderEpisodeDTO{
				ID:        ep.ID.String(),
				StreamID:  ep.StreamID,
				Title:     ep.Title,
				Season:    ep.Season.String(),
				Number:    ep.Number.String(),
				Subtitles: subs,
			}
		}
		seasons[i] = ProviderSeasonDTO{
			Number:   int(s.Number),
			Name:     s.Name,
			Episodes: eps,
		}
	}

	subtitles := make([]ProviderSubtitleDTO, len(detail.Subtitles))
	for i, sub := range detail.Subtitles {
		subtitles[i] = ProviderSubtitleDTO{
			ID:       sub.ID,
			Language: sub.Language,
			Label:    sub.Label,
			Format:   sub.Format,
			URL:      sub.URL,
		}
	}

	item := detail.Item
	return &MediaDetail{
		Item: MediaItemDTO{
			ID:         item.ID().String(),
			Title:      item.Title(),
			Year:       item.Year(),
			MediaType:  item.MediaType(),
			PosterURL:  item.PosterURL(),
			ProviderID: item.ProviderID().String(),
		},
		Seasons:   seasons,
		StreamID:  detail.StreamID,
		Subtitles: subtitles,
	}
}
// toProviderStreamResultDTO converts a domain stream result to DTO.
func toProviderStreamResultDTO(result *provider.StreamResult) *ProviderStreamResultDTO {
	alternates := make([]*ProviderStreamSource, len(result.Alternates))
	for i, alt := range result.Alternates {
		subs := make([]ProviderSubtitleDTO, len(alt.Subtitles))
		for j, sub := range alt.Subtitles {
			subs[j] = ProviderSubtitleDTO{
				ID:       sub.ID,
				Language: sub.Language,
				Label:    sub.Label,
				Format:   sub.Format,
				URL:      sub.URL,
			}
		}
		alternates[i] = &ProviderStreamSource{
			Name:      alt.Name,
			Title:     alt.Title,
			URL:       string(alt.URL),
			Quality:   alt.Quality.String(),
			Format:    alt.Format.String(),
			IsHLS:     alt.IsHLS,
			AudioType: alt.AudioType.String(),
			AudioLang: alt.AudioLang,
			Headers:   alt.Headers,
			Subtitles: subs,
		}
	}

	subtitles := make([]ProviderSubtitleDTO, len(result.Subtitles))
	for i, sub := range result.Subtitles {
		subtitles[i] = ProviderSubtitleDTO{
			ID:       sub.ID,
			Language: sub.Language,
			Label:    sub.Label,
			Format:   sub.Format,
			URL:      sub.URL,
		}
	}

	return &ProviderStreamResultDTO{
		Primary: &ProviderStreamSource{
			Name:      result.Primary.Name,
			Title:     result.Primary.Title,
			URL:       string(result.Primary.URL),
			Quality:   result.Primary.Quality.String(),
			Format:    result.Primary.Format.String(),
			IsHLS:     result.Primary.IsHLS,
			AudioType: result.Primary.AudioType.String(),
			AudioLang: result.Primary.AudioLang,
			Headers:   result.Primary.Headers,
			Subtitles: subtitles,
		},
		Alternates: alternates,
		Subtitles:  subtitles,
	}
}
