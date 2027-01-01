package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	appProvider "anthology-dav/internal/application/provider"
	"anthology-dav/internal/application"
)

type ProviderHandler struct {
	app *application.Application
}

func NewProviderHandler(app *application.Application) *ProviderHandler {
	return &ProviderHandler{app: app}
}

func (h *ProviderHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-provider",
		Method:      http.MethodGet,
		Path:        "/providers/{id}",
		Summary:     "Get provider by ID",
		Tags:        []string{"Providers"},
	}, h.getProvider)

	huma.Register(api, huma.Operation{
		OperationID: "list-providers",
		Method:      http.MethodGet,
		Path:        "/providers",
		Summary:     "List all providers",
		Tags:        []string{"Providers"},
	}, h.listProviders)

	huma.Register(api, huma.Operation{
		OperationID: "register-provider",
		Method:      http.MethodPost,
		Path:        "/providers",
		Summary:     "Register a new provider",
		Tags:        []string{"Providers"},
	}, h.registerProvider)

	huma.Register(api, huma.Operation{
		OperationID: "update-provider",
		Method:      http.MethodPut,
		Path:        "/providers/{id}",
		Summary:     "Update a provider",
		Tags:        []string{"Providers"},
	}, h.updateProvider)

	huma.Register(api, huma.Operation{
		OperationID: "delete-provider",
		Method:      http.MethodDelete,
		Path:        "/providers/{id}",
		Summary:     "Delete a provider",
		Tags:        []string{"Providers"},
	}, h.deleteProvider)

	huma.Register(api, huma.Operation{
		OperationID: "get-provider-catalog",
		Method:      http.MethodGet,
		Path:        "/providers/{id}/catalog",
		Summary:     "Get provider catalog",
		Tags:        []string{"Providers"},
	}, h.getProviderCatalog)

	huma.Register(api, huma.Operation{
		OperationID: "search-provider",
		Method:      http.MethodGet,
		Path:        "/providers/{id}/search",
		Summary:     "Search provider catalog",
		Tags:        []string{"Providers"},
	}, h.searchProvider)

	huma.Register(api, huma.Operation{
		OperationID: "get-provider-details",
		Method:      http.MethodGet,
		Path:        "/providers/{id}/media/{media_id}",
		Summary:     "Get media details from provider",
		Tags:        []string{"Providers"},
	}, h.getProviderDetails)

	huma.Register(api, huma.Operation{
		OperationID: "get-provider-episodes",
		Method:      http.MethodGet,
		Path:        "/providers/{id}/media/{media_id}/episodes",
		Summary:     "Get episodes for series from provider",
		Tags:        []string{"Providers"},
	}, h.getProviderEpisodes)

	huma.Register(api, huma.Operation{
		OperationID: "resolve-provider-stream",
		Method:      http.MethodGet,
		Path:        "/providers/{id}/media/{media_id}/stream",
		Summary:     "Resolve stream from provider",
		Tags:        []string{"Providers"},
	}, h.resolveProviderStream)
}

type GetProviderInput struct {
	ID string `path:"id" doc:"Provider ID" example:"webteizle"`
}

type GetProviderOutput struct {
	Body *appProvider.ProviderDTO
}

func (h *ProviderHandler) getProvider(ctx context.Context, input *GetProviderInput) (*GetProviderOutput, error) {
	result, err := h.app.Queries.GetProvider.Handle(ctx, appProvider.GetProviderQuery{ID: input.ID})
	if err != nil {
		return nil, huma.Error404NotFound("provider not found")
	}
	return &GetProviderOutput{Body: &result}, nil
}

type ListProvidersInput struct {
	EnabledOnly bool `query:"enabled_only" default:"false" doc:"Filter to enabled providers only"`
}

type ListProvidersOutput struct {
	Body []appProvider.ProviderDTO
}

func (h *ProviderHandler) listProviders(ctx context.Context, input *ListProvidersInput) (*ListProvidersOutput, error) {
	result, err := h.app.Queries.ListProviders.Handle(ctx, appProvider.ListProvidersQuery{EnabledOnly: input.EnabledOnly})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to list providers")
	}
	return &ListProvidersOutput{Body: result}, nil
}

type RegisterProviderInput struct {
	Body struct {
		Name       string   `json:"name" required:"true" example:"My Provider"`
		BaseURL    string   `json:"base_url" required:"true" example:"https://example.com"`
		Priority   int      `json:"priority" default:"0" example:"10"`
		Categories []string `json:"categories" example:"[\"movie\",\"series\"]"`
	}
}

type RegisterProviderOutput struct {
	Body struct {
		ID string `json:"id"`
	}
}

func (h *ProviderHandler) registerProvider(ctx context.Context, input *RegisterProviderInput) (*RegisterProviderOutput, error) {
	id, err := h.app.Commands.RegisterProvider.Handle(ctx, appProvider.RegisterProviderCommand{
		Name:       input.Body.Name,
		BaseURL:    input.Body.BaseURL,
		Priority:   input.Body.Priority,
		Categories: input.Body.Categories,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to register provider")
	}
	return &RegisterProviderOutput{Body: struct{ ID string `json:"id"` }{ID: id}}, nil
}

type UpdateProviderInput struct {
	ID string `path:"id" doc:"Provider ID" example:"webteizle"`
	Body struct {
		BaseURL    *string `json:"base_url" example:"https://new.example.com"`
		Enabled    *bool   `json:"enabled" example:"true"`
		Priority   *int    `json:"priority" example:"20"`
		Categories []string `json:"categories" example:"[\"movie\",\"series\"]"`
	}
}

type UpdateProviderOutput struct{}

func (h *ProviderHandler) updateProvider(ctx context.Context, input *UpdateProviderInput) (*UpdateProviderOutput, error) {
	_, err := h.app.Commands.UpdateProvider.Handle(ctx, appProvider.UpdateProviderCommand{
		ID:          input.ID,
		BaseURL:     "",
		Enabled:     input.Body.Enabled,
		Priority:    input.Body.Priority,
		Categories:  input.Body.Categories,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to update provider")
	}
	return &UpdateProviderOutput{}, nil
}

type DeleteProviderInput struct {
	ID string `path:"id" doc:"Provider ID" example:"webteizle"`
}

type DeleteProviderOutput struct{}

func (h *ProviderHandler) deleteProvider(ctx context.Context, input *DeleteProviderInput) (*DeleteProviderOutput, error) {
	_, err := h.app.Commands.DeleteProvider.Handle(ctx, appProvider.DeleteProviderCommand{ID: input.ID})
	if err != nil {
		return nil, huma.Error404NotFound("provider not found")
	}
	return &DeleteProviderOutput{}, nil
}

type GetProviderCatalogInput struct {
	ID   string `path:"id" doc:"Provider ID" example:"webteizle"`
	Page int    `query:"page" default:"1" minimum:"1" doc:"Page number"`
}

type GetProviderCatalogOutput struct {
	Body *appProvider.CatalogResult
}

func (h *ProviderHandler) getProviderCatalog(ctx context.Context, input *GetProviderCatalogInput) (*GetProviderCatalogOutput, error) {
	result, err := h.app.Queries.GetProviderCatalog.Handle(ctx, appProvider.GetProviderCatalogQuery{
		ProviderID: input.ID,
		Page:       input.Page,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to get catalog")
	}
	return &GetProviderCatalogOutput{Body: &result}, nil
}

type SearchProviderInput struct {
	ID string `path:"id" doc:"Provider ID" example:"webteizle"`
	Q  string `query:"q" required:"true" doc:"Search query" example:"Inception"`
}

type SearchProviderOutput struct {
	Body *appProvider.CatalogResult
}

func (h *ProviderHandler) searchProvider(ctx context.Context, input *SearchProviderInput) (*SearchProviderOutput, error) {
	result, err := h.app.Queries.SearchProvider.Handle(ctx, appProvider.SearchProviderQuery{
		ProviderID: input.ID,
		Query:      input.Q,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("search failed")
	}
	return &SearchProviderOutput{Body: &result}, nil
}

type GetProviderDetailsInput struct {
	ID       string `path:"id" doc:"Provider ID" example:"webteizle"`
	MediaID  string `path:"media_id" doc:"Media ID" example:"movie:123"`
}

type GetProviderDetailsOutput struct {
	Body *appProvider.MediaDetail
}

func (h *ProviderHandler) getProviderDetails(ctx context.Context, input *GetProviderDetailsInput) (*GetProviderDetailsOutput, error) {
	result, err := h.app.Queries.GetProviderDetails.Handle(ctx, appProvider.GetProviderDetailsQuery{
		ProviderID: input.ID,
		MediaID:    input.MediaID,
	})
	if err != nil {
		return nil, huma.Error404NotFound("media not found")
	}
	return &GetProviderDetailsOutput{Body: result}, nil
}

type GetProviderEpisodesInput struct {
	ID      string `path:"id" doc:"Provider ID" example:"webteizle"`
	MediaID string `path:"media_id" doc:"Media ID" example:"movie:123"`
	Season  int    `query:"season" required:"true" minimum:"1" doc:"Season number"`
}

type GetProviderEpisodesOutput struct {
	Body []appProvider.ProviderEpisodeDTO
}

func (h *ProviderHandler) getProviderEpisodes(ctx context.Context, input *GetProviderEpisodesInput) (*GetProviderEpisodesOutput, error) {
	result, err := h.app.Queries.GetProviderEpisodes.Handle(ctx, appProvider.GetProviderEpisodesQuery{
		ProviderID: input.ID,
		MediaID:    input.MediaID,
		Season:     input.Season,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to get episodes")
	}
	dtos := make([]appProvider.ProviderEpisodeDTO, len(result))
	for i, ep := range result {
		dtos[i] = appProvider.ProviderEpisodeDTO{
			ID:        ep.ID,
			StreamID:  ep.StreamID,
			Title:     ep.Title,
			Season:    ep.Season,
			Number:    ep.Number,
			Subtitles: ep.Subtitles,
		}
	}
	return &GetProviderEpisodesOutput{Body: dtos}, nil
}

type ResolveProviderStreamInput struct {
	ID       string `path:"id" doc:"Provider ID" example:"webteizle"`
	MediaID  string `path:"media_id" doc:"Media ID" example:"movie:123"`
	Season   int    `query:"season" minimum:"1" doc:"Season number"`
	Episode  int    `query:"episode" minimum:"1" doc:"Episode number"`
}

type ResolveProviderStreamOutput struct {
	Body *appProvider.ProviderStreamResultDTO
}

func (h *ProviderHandler) resolveProviderStream(ctx context.Context, input *ResolveProviderStreamInput) (*ResolveProviderStreamOutput, error) {
	result, err := h.app.Queries.ResolveProviderStream.Handle(ctx, appProvider.ResolveProviderStreamQuery{
		ProviderID: input.ID,
		StreamID:   input.MediaID,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to resolve stream")
	}
	return &ResolveProviderStreamOutput{Body: result}, nil
}