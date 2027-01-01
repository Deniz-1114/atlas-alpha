package library

import (
	"context"
	"fmt"

	"anthology-dav/internal/application/core"
	"anthology-dav/internal/domain/library"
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
	ProviderID    shared.ProviderID
}

// AddToLibraryHandler handles AddToLibraryCommand.
type AddToLibraryHandler struct {
	repo      library.LibraryRepository
	publisher core.EventPublisher
}

func NewAddToLibraryHandler(repo library.LibraryRepository, pub core.EventPublisher) *AddToLibraryHandler {
	return &AddToLibraryHandler{repo: repo, publisher: pub}
}

func (h *AddToLibraryHandler) Handle(ctx context.Context, cmd AddToLibraryCommand) (string, error) {
	item, err := library.NewLibraryItem(
		cmd.TMDBID,
		cmd.Title,
		cmd.OriginalTitle,
		cmd.Year,
		cmd.MediaType,
		cmd.PosterURL,
		cmd.BackdropURL,
		cmd.Overview,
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

	return item.ID().String(), nil
}

// RemoveFromLibraryCommand removes a media item from the library.
type RemoveFromLibraryCommand struct {
	ID string
}

// RemoveFromLibraryHandler handles RemoveFromLibraryCommand.
type RemoveFromLibraryHandler struct {
	repo library.LibraryRepository
}

func NewRemoveFromLibraryHandler(repo library.LibraryRepository) *RemoveFromLibraryHandler {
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
	repo library.LibraryRepository
}

func NewSetPreferredProviderHandler(repo library.LibraryRepository) *SetPreferredProviderHandler {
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

// AddWatchlistCommand adds a search query to the watchlist.
type AddWatchlistCommand struct {
	Query      string
	ProviderID shared.ProviderID
}

// AddWatchlistHandler handles AddWatchlistCommand.
type AddWatchlistHandler struct {
	repo      library.WatchlistRepository
	publisher core.EventPublisher
}

func NewAddWatchlistHandler(repo library.WatchlistRepository, pub core.EventPublisher) *AddWatchlistHandler {
	return &AddWatchlistHandler{repo: repo, publisher: pub}
}

func (h *AddWatchlistHandler) Handle(ctx context.Context, cmd AddWatchlistCommand) (string, error) {
	item, err := library.NewWatchlistItem(cmd.Query, cmd.ProviderID)
	if err != nil {
		return "", fmt.Errorf("add to watchlist: %w", err)
	}

	if err := h.repo.Save(ctx, item); err != nil {
		return "", fmt.Errorf("add to watchlist: save: %w", err)
	}

	return item.ID(), nil
}

// RemoveWatchlistCommand removes a search query from the watchlist.
type RemoveWatchlistCommand struct {
	ID string
}

// RemoveWatchlistHandler handles RemoveWatchlistCommand.
type RemoveWatchlistHandler struct {
	repo library.WatchlistRepository
}

func NewRemoveWatchlistHandler(repo library.WatchlistRepository) *RemoveWatchlistHandler {
	return &RemoveWatchlistHandler{repo: repo}
}

func (h *RemoveWatchlistHandler) Handle(ctx context.Context, cmd RemoveWatchlistCommand) (struct{}, error) {
	if cmd.ID == "" {
		return struct{}{}, fmt.Errorf("remove from watchlist: %w", shared.ErrInvalidInput)
	}

	if err := h.repo.Delete(ctx, cmd.ID); err != nil {
		return struct{}{}, fmt.Errorf("remove from watchlist: %w", err)
	}

	return struct{}{}, nil
}

// Compile-time interface checks
var _ core.CommandHandler[AddToLibraryCommand, string] = (*AddToLibraryHandler)(nil)
var _ core.CommandHandler[RemoveFromLibraryCommand, struct{}] = (*RemoveFromLibraryHandler)(nil)
var _ core.CommandHandler[SetPreferredProviderCommand, struct{}] = (*SetPreferredProviderHandler)(nil)
var _ core.CommandHandler[AddWatchlistCommand, string] = (*AddWatchlistHandler)(nil)
var _ core.CommandHandler[RemoveWatchlistCommand, struct{}] = (*RemoveWatchlistHandler)(nil)