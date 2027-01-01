package live

import (
	"context"
	"fmt"

	"anthology-dav/internal/application/core"
	"anthology-dav/internal/domain/live"
	"anthology-dav/internal/domain/shared"
)

// GetChannelQuery retrieves a channel by ID.
type GetChannelQuery struct {
	ID string
}

// GetChannelHandler handles GetChannelQuery.
type GetChannelHandler struct {
	repo live.ChannelRepository
}

func NewGetChannelHandler(repo live.ChannelRepository) *GetChannelHandler {
	return &GetChannelHandler{repo: repo}
}

func (h *GetChannelHandler) Handle(ctx context.Context, q GetChannelQuery) (ChannelDTO, error) {
	if q.ID == "" {
		return ChannelDTO{}, fmt.Errorf("get channel: %w", shared.ErrInvalidInput)
	}

	ch, err := h.repo.FindByID(ctx, q.ID)
	if err != nil {
		return ChannelDTO{}, fmt.Errorf("get channel: %w", err)
	}

	return toChannelDTO(ch), nil
}

// ListChannelsQuery lists channels with optional filtering.
type ListChannelsQuery struct {
	Group       string
	EnabledOnly bool
}

// ListChannelsHandler handles ListChannelsQuery.
type ListChannelsHandler struct {
	repo live.ChannelRepository
}

func NewListChannelsHandler(repo live.ChannelRepository) *ListChannelsHandler {
	return &ListChannelsHandler{repo: repo}
}

func (h *ListChannelsHandler) Handle(ctx context.Context, q ListChannelsQuery) ([]ChannelDTO, error) {
	var channels []*live.Channel
	var err error

	if q.EnabledOnly {
		channels, err = h.repo.FindEnabled(ctx)
	} else if q.Group != "" {
		channels, err = h.repo.FindByGroup(ctx, q.Group)
	} else {
		channels, err = h.repo.FindAll(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("list channels: %w", err)
	}

	dtos := make([]ChannelDTO, len(channels))
	for i, ch := range channels {
		dtos[i] = toChannelDTO(ch)
	}
	return dtos, nil
}

// GetM3USourcesQuery retrieves all M3U sources.
type GetM3USourcesQuery struct{}

// GetM3USourcesHandler handles GetM3USourcesQuery.
type GetM3USourcesHandler struct {
	// Would need M3USourceRepository
}

func NewGetM3USourcesHandler() *GetM3USourcesHandler {
	return &GetM3USourcesHandler{}
}

func (h *GetM3USourcesHandler) Handle(ctx context.Context, q GetM3USourcesQuery) ([]M3USourceDTO, error) {
	// Implementation would fetch from repository
	return nil, fmt.Errorf("not implemented")
}

// GetEPGSourcesQuery retrieves all EPG sources.
type GetEPGSourcesQuery struct{}

// GetEPGSourcesHandler handles GetEPGSourcesQuery.
type GetEPGSourcesHandler struct {
	// Would need EPGSourceRepository
}

func NewGetEPGSourcesHandler() *GetEPGSourcesHandler {
	return &GetEPGSourcesHandler{}
}

func (h *GetEPGSourcesHandler) Handle(ctx context.Context, q GetEPGSourcesQuery) ([]EPGSourceDTO, error) {
	return nil, fmt.Errorf("not implemented")
}

// GetChannelSourcesQuery gets sources for a channel.
type GetChannelSourcesQuery struct {
	ChannelID string
}

// GetChannelSourcesHandler handles GetChannelSourcesQuery.
type GetChannelSourcesHandler struct {
	repo live.ChannelRepository
}

func NewGetChannelSourcesHandler(repo live.ChannelRepository) *GetChannelSourcesHandler {
	return &GetChannelSourcesHandler{repo: repo}
}

func (h *GetChannelSourcesHandler) Handle(ctx context.Context, q GetChannelSourcesQuery) ([]ChannelSourceDTO, error) {
	ch, err := h.repo.FindByID(ctx, q.ChannelID)
	if err != nil {
		return nil, fmt.Errorf("get channel sources: %w", err)
	}

	sources := make([]ChannelSourceDTO, len(ch.Sources()))
	for i, s := range ch.Sources() {
		sources[i] = ChannelSourceDTO{
			ID:           s.ID(),
			Name:         s.Name(),
			URL:          s.URL().String(),
			Quality:      s.Quality().String(),
			Priority:     s.Priority(),
			Enabled:      s.Enabled(),
			Headers:      s.Headers(),
			RequiresAuth: s.RequiresAuth(),
		}
	}
	return sources, nil
}

// toChannelDTO converts a domain channel to DTO.
func toChannelDTO(ch *live.Channel) ChannelDTO {
	sources := make([]ChannelSourceDTO, len(ch.Sources()))
	for i, s := range ch.Sources() {
		sources[i] = ChannelSourceDTO{
			ID:           s.ID(),
			Name:         s.Name(),
			URL:          s.URL().String(),
			Quality:      s.Quality().String(),
			Priority:     s.Priority(),
			Enabled:      s.Enabled(),
			Headers:      s.Headers(),
			RequiresAuth: s.RequiresAuth(),
		}
	}

	return ChannelDTO{
		ID:         ch.ID(),
		Name:       ch.Name(),
		Group:      ch.Group(),
		Logo:       ch.Logo(),
		TvgID:      ch.TVGID(),
		TvgName:    ch.TVGName(),
		TvgLogo:    ch.TVGLogo(),
		TvgShift:   ch.TVGShift(),
		TvgChno:    ch.TVGChno(),
		TvcGuide:   ch.TVCGuide(),
		Categories: ch.Categories(),
		Enabled:    ch.Enabled(),
		Sources:    sources,
		CreatedAt:  ch.CreatedAt().Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  ch.UpdatedAt().Format("2006-01-02T15:04:05Z07:00"),
	}
}

// Compile-time interface checks
var _ core.QueryHandler[GetChannelQuery, ChannelDTO] = (*GetChannelHandler)(nil)
var _ core.QueryHandler[ListChannelsQuery, []ChannelDTO] = (*ListChannelsHandler)(nil)
var _ core.QueryHandler[GetChannelSourcesQuery, []ChannelSourceDTO] = (*GetChannelSourcesHandler)(nil)