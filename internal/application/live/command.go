package live

import (
	"context"
	"fmt"

	"anthology-dav/internal/application/core"
	"anthology-dav/internal/domain/live"
	"anthology-dav/internal/domain/shared"
)

// AddChannelCommand adds a new live channel.
type AddChannelCommand struct {
	Name        string
	Group       string
	Logo        string
	TvgID       string
	TvgName     string
	TvgLogo     string
	TvgShift    string
	TvgChno     string
	TvcGuide    string
	Categories  []string
}

// AddChannelHandler handles AddChannelCommand.
type AddChannelHandler struct {
	repo      live.ChannelRepository
	publisher core.EventPublisher
}

func NewAddChannelHandler(repo live.ChannelRepository, pub core.EventPublisher) *AddChannelHandler {
	return &AddChannelHandler{repo: repo, publisher: pub}
}

func (h *AddChannelHandler) Handle(ctx context.Context, cmd AddChannelCommand) (string, error) {
	ch, err := live.NewChannel(cmd.Name, cmd.Group, cmd.Logo)
	if err != nil {
		return "", fmt.Errorf("add channel: %w", err)
	}

	if cmd.TvgID != "" || cmd.TvgName != "" || cmd.TvgLogo != "" {
		ch.SetEPGInfo(cmd.TvgID, cmd.TvgName, cmd.TvgLogo, cmd.TvgShift, cmd.TvgChno, cmd.TvcGuide)
	}

	if cmd.Categories != nil {
		ch.SetCategories(cmd.Categories)
	}

	if err := h.repo.Save(ctx, ch); err != nil {
		return "", fmt.Errorf("add channel: save: %w", err)
	}

	return ch.ID(), nil
}

// UpdateChannelCommand updates an existing channel.
type UpdateChannelCommand struct {
	ID          string
	Name        string
	Group       string
	Logo        string
	TvgID       string
	TvgName     string
	TvgLogo     string
	TvgShift    string
	TvgChno     string
	TvcGuide    string
	Categories  []string
	Enabled     *bool
}

// UpdateChannelHandler handles UpdateChannelCommand.
type UpdateChannelHandler struct {
	repo live.ChannelRepository
}

func NewUpdateChannelHandler(repo live.ChannelRepository) *UpdateChannelHandler {
	return &UpdateChannelHandler{repo: repo}
}

func (h *UpdateChannelHandler) Handle(ctx context.Context, cmd UpdateChannelCommand) (struct{}, error) {
	ch, err := h.repo.FindByID(ctx, cmd.ID)
	if err != nil {
		return struct{}{}, fmt.Errorf("update channel: %w", err)
	}

	if cmd.Name != "" {
		// Note: Channel name is immutable after creation in current domain model
		// Would need to add a SetName method if name changes are allowed
	}

	if cmd.Group != "" {
		// Need to add SetGroup method
	}

	if cmd.Logo != "" {
		// Need to add SetLogo method
	}

	if cmd.TvgID != "" || cmd.TvgName != "" || cmd.TvgLogo != "" {
		ch.SetEPGInfo(cmd.TvgID, cmd.TvgName, cmd.TvgLogo, cmd.TvgShift, cmd.TvgChno, cmd.TvcGuide)
	}

	if cmd.Categories != nil {
		ch.SetCategories(cmd.Categories)
	}

	if cmd.Enabled != nil {
		ch.SetEnabled(*cmd.Enabled)
	}

	if err := h.repo.Save(ctx, ch); err != nil {
		return struct{}{}, fmt.Errorf("update channel: save: %w", err)
	}

	return struct{}{}, nil
}

// DeleteChannelCommand deletes a channel.
type DeleteChannelCommand struct {
	ID string
}

// DeleteChannelHandler handles DeleteChannelCommand.
type DeleteChannelHandler struct {
	repo live.ChannelRepository
}

func NewDeleteChannelHandler(repo live.ChannelRepository) *DeleteChannelHandler {
	return &DeleteChannelHandler{repo: repo}
}

func (h *DeleteChannelHandler) Handle(ctx context.Context, cmd DeleteChannelCommand) (struct{}, error) {
	if cmd.ID == "" {
		return struct{}{}, fmt.Errorf("delete channel: %w", shared.ErrInvalidInput)
	}

	if err := h.repo.Delete(ctx, cmd.ID); err != nil {
		return struct{}{}, fmt.Errorf("delete channel: %w", err)
	}

	return struct{}{}, nil
}

// AddChannelSourceCommand adds a source to a channel.
type AddChannelSourceCommand struct {
	ChannelID string
	Name      string
	URL       shared.StreamURL
	Quality   shared.Quality
	Priority  int
}

// AddChannelSourceHandler handles AddChannelSourceCommand.
type AddChannelSourceHandler struct {
	repo live.ChannelRepository
}

func NewAddChannelSourceHandler(repo live.ChannelRepository) *AddChannelSourceHandler {
	return &AddChannelSourceHandler{repo: repo}
}

func (h *AddChannelSourceHandler) Handle(ctx context.Context, cmd AddChannelSourceCommand) (string, error) {
	ch, err := h.repo.FindByID(ctx, cmd.ChannelID)
	if err != nil {
		return "", fmt.Errorf("add channel source: %w", err)
	}

	source := live.NewChannelSource(cmd.Name, cmd.URL, cmd.Quality, cmd.Priority)
	ch.AddSource(source)

	if err := h.repo.Save(ctx, ch); err != nil {
		return "", fmt.Errorf("add channel source: save: %w", err)
	}

	return source.ID(), nil
}

// AddM3USourceCommand adds an M3U playlist source.
type AddM3USourceCommand struct {
	URL        string
	Name       string
	Categories []string
}

// AddM3USourceHandler handles AddM3USourceCommand.
type AddM3USourceHandler struct {
	// Would need M3USourceRepository
}

func NewAddM3USourceHandler() *AddM3USourceHandler {
	return &AddM3USourceHandler{}
}

func (h *AddM3USourceHandler) Handle(ctx context.Context, cmd AddM3USourceCommand) (string, error) {
	m3u, err := live.NewM3USource(cmd.URL, cmd.Name, cmd.Categories)
	if err != nil {
		return "", fmt.Errorf("add m3u source: %w", err)
	}
	// Save to repository
	return m3u.ID(), nil
}

// AddEPGSourceCommand adds an EPG source.
type AddEPGSourceCommand struct {
	URL  string
	Name string
}

// AddEPGSourceHandler handles AddEPGSourceCommand.
type AddEPGSourceHandler struct {
	// Would need EPGSourceRepository
}

func NewAddEPGSourceHandler() *AddEPGSourceHandler {
	return &AddEPGSourceHandler{}
}

func (h *AddEPGSourceHandler) Handle(ctx context.Context, cmd AddEPGSourceCommand) (string, error) {
	epg, err := live.NewEPGSource(cmd.URL, cmd.Name)
	if err != nil {
		return "", fmt.Errorf("add epg source: %w", err)
	}
	// Save to repository
	return epg.ID(), nil
}

// Compile-time interface checks
var _ core.CommandHandler[AddChannelCommand, string] = (*AddChannelHandler)(nil)
var _ core.CommandHandler[UpdateChannelCommand, struct{}] = (*UpdateChannelHandler)(nil)
var _ core.CommandHandler[DeleteChannelCommand, struct{}] = (*DeleteChannelHandler)(nil)
var _ core.CommandHandler[AddChannelSourceCommand, string] = (*AddChannelSourceHandler)(nil)
var _ core.CommandHandler[AddM3USourceCommand, string] = (*AddM3USourceHandler)(nil)
var _ core.CommandHandler[AddEPGSourceCommand, string] = (*AddEPGSourceHandler)(nil)