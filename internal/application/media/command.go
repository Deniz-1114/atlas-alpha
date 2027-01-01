package media

import (
	"context"
	"fmt"

	"anthology-dav/internal/application/core"
	"anthology-dav/internal/domain/media"
	"anthology-dav/internal/domain/shared"
)

// AddToLibraryCommand adds a media item to the user's library.
type AddToLibraryCommand struct {
	TMDBID        int
	Title         string
	OriginalTitle string
	Year          string
	MediaType     shared.MediaType
	PosterURL     string
	BackdropURL   string
	Overview      string
	Genres        []string
	ProviderID    shared.ProviderID
}

// AddToLibraryHandler handles AddToLibraryCommand.
type AddToLibraryHandler struct {
	repo      media.MediaRepository
	publisher core.EventPublisher
}

func NewAddToLibraryHandler(repo media.MediaRepository, pub core.EventPublisher) *AddToLibraryHandler {
	return &AddToLibraryHandler{repo: repo, publisher: pub}
}

func (h *AddToLibraryHandler) Handle(ctx context.Context, cmd AddToLibraryCommand) (string, error) {
	item, err := media.NewMediaItem(
		cmd.TMDBID,
		cmd.Title,
		cmd.OriginalTitle,
		cmd.Year,
		cmd.MediaType,
		cmd.PosterURL,
		cmd.BackdropURL,
		cmd.Overview,
		cmd.Genres,
	)
	if err != nil {
		return "", fmt.Errorf("add to library: %w", err)
	}

	if !cmd.ProviderID.IsEmpty() {
		item.SetSelectedProvider(cmd.ProviderID)
	}

	if err := h.repo.Save(ctx, item); err != nil {
		return "", fmt.Errorf("add to library: save: %w", err)
	}

	// if err := h.publisher.Publish(ctx, item.Events()...); err != nil {
	//     return "", fmt.Errorf("add to library: publish events: %w", err)
	// }

	return item.ID().String(), nil
}

// RemoveFromLibraryCommand removes a media item from the library.
type RemoveFromLibraryCommand struct {
	ID string
}

// RemoveFromLibraryHandler handles RemoveFromLibraryCommand.
type RemoveFromLibraryHandler struct {
	repo media.MediaRepository
}

func NewRemoveFromLibraryHandler(repo media.MediaRepository) *RemoveFromLibraryHandler {
	return &RemoveFromLibraryHandler{repo: repo}
}

func (h *RemoveFromLibraryHandler) Handle(ctx context.Context, cmd RemoveFromLibraryCommand) (struct{}, error) {
	id := shared.MediaID(cmd.ID)
	if id == "" {
		return struct{}{}, fmt.Errorf("remove from library: %w", shared.ErrInvalidInput)
	}

	if err := h.repo.Delete(ctx, id); err != nil {
		return struct{}{}, fmt.Errorf("remove from library: %w", err)
	}

	return struct{}{}, nil
}

// SetPreferredProviderCommand sets the preferred provider for a library item.
type SetPreferredProviderCommand struct {
	ID         string
	ProviderID shared.ProviderID
}

// SetPreferredProviderHandler handles SetPreferredProviderCommand.
type SetPreferredProviderHandler struct {
	repo media.MediaRepository
}

func NewSetPreferredProviderHandler(repo media.MediaRepository) *SetPreferredProviderHandler {
	return &SetPreferredProviderHandler{repo: repo}
}

func (h *SetPreferredProviderHandler) Handle(ctx context.Context, cmd SetPreferredProviderCommand) (struct{}, error) {
	id := shared.MediaID(cmd.ID)
	if id == "" {
		return struct{}{}, fmt.Errorf("set preferred provider: %w", shared.ErrInvalidInput)
	}

	item, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return struct{}{}, fmt.Errorf("set preferred provider: %w", err)
	}

	item.SetSelectedProvider(cmd.ProviderID)

	if err := h.repo.Save(ctx, item); err != nil {
		return struct{}{}, fmt.Errorf("set preferred provider: save: %w", err)
	}

	return struct{}{}, nil
}

// Compile-time interface checks
var _ core.CommandHandler[AddToLibraryCommand, string] = (*AddToLibraryHandler)(nil)
var _ core.CommandHandler[RemoveFromLibraryCommand, struct{}] = (*RemoveFromLibraryHandler)(nil)
var _ core.CommandHandler[SetPreferredProviderCommand, struct{}] = (*SetPreferredProviderHandler)(nil)