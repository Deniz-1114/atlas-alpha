package provider

import (
	"context"
	"fmt"

	"anthology-dav/internal/application/core"
	"anthology-dav/internal/domain/provider"
	"anthology-dav/internal/domain/shared"
)

// RegisterProviderCommand registers a new provider.
type RegisterProviderCommand struct {
	Name       string
	BaseURL    string
	Priority   int
	Categories []string
}

// RegisterProviderHandler handles RegisterProviderCommand.
type RegisterProviderHandler struct {
	repo      provider.ProviderRepository
	publisher core.EventPublisher
}

func NewRegisterProviderHandler(repo provider.ProviderRepository, pub core.EventPublisher) *RegisterProviderHandler {
	return &RegisterProviderHandler{repo: repo, publisher: pub}
}

func (h *RegisterProviderHandler) Handle(ctx context.Context, cmd RegisterProviderCommand) (string, error) {
	p, err := provider.NewProvider(cmd.Name, cmd.BaseURL, cmd.Priority, cmd.Categories)
	if err != nil {
		return "", fmt.Errorf("register provider: %w", err)
	}

	if err := h.repo.Save(ctx, p); err != nil {
		return "", fmt.Errorf("register provider: save: %w", err)
	}

	// if err := h.publisher.Publish(ctx, p.Events()...); err != nil {
	//     return "", fmt.Errorf("register provider: publish events: %w", err)
	// }

	return p.ID().String(), nil
}

// UpdateProviderCommand updates an existing provider.
type UpdateProviderCommand struct {
	ID          string
	BaseURL     string
	Enabled     *bool
	Priority    *int
	Categories  []string
}

// UpdateProviderHandler handles UpdateProviderCommand.
type UpdateProviderHandler struct {
	repo provider.ProviderRepository
}

func NewUpdateProviderHandler(repo provider.ProviderRepository) *UpdateProviderHandler {
	return &UpdateProviderHandler{repo: repo}
}

func (h *UpdateProviderHandler) Handle(ctx context.Context, cmd UpdateProviderCommand) (struct{}, error) {
	id := shared.ProviderID(cmd.ID)
	if id.IsEmpty() {
		return struct{}{}, fmt.Errorf("update provider: %w", shared.ErrInvalidInput)
	}

	p, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return struct{}{}, fmt.Errorf("update provider: %w", err)
	}

	if cmd.BaseURL != "" {
		if err := p.SetBaseURL(cmd.BaseURL); err != nil {
			return struct{}{}, fmt.Errorf("update provider: %w", err)
		}
	}

	if cmd.Enabled != nil {
		p.SetEnabled(*cmd.Enabled)
	}

	if cmd.Priority != nil {
		p.SetPriority(*cmd.Priority)
	}

	if cmd.Categories != nil {
		p.SetCategories(cmd.Categories)
	}

	if err := h.repo.Save(ctx, p); err != nil {
		return struct{}{}, fmt.Errorf("update provider: save: %w", err)
	}

	return struct{}{}, nil
}

// DeleteProviderCommand deletes a provider.
type DeleteProviderCommand struct {
	ID string
}

// DeleteProviderHandler handles DeleteProviderCommand.
type DeleteProviderHandler struct {
	repo provider.ProviderRepository
}

func NewDeleteProviderHandler(repo provider.ProviderRepository) *DeleteProviderHandler {
	return &DeleteProviderHandler{repo: repo}
}

func (h *DeleteProviderHandler) Handle(ctx context.Context, cmd DeleteProviderCommand) (struct{}, error) {
	id := shared.ProviderID(cmd.ID)
	if id.IsEmpty() {
		return struct{}{}, fmt.Errorf("delete provider: %w", shared.ErrInvalidInput)
	}

	if err := h.repo.Delete(ctx, id); err != nil {
		return struct{}{}, fmt.Errorf("delete provider: %w", err)
	}

	return struct{}{}, nil
}

// Compile-time interface checks
var _ core.CommandHandler[RegisterProviderCommand, string] = (*RegisterProviderHandler)(nil)
var _ core.CommandHandler[UpdateProviderCommand, struct{}] = (*UpdateProviderHandler)(nil)
var _ core.CommandHandler[DeleteProviderCommand, struct{}] = (*DeleteProviderHandler)(nil)