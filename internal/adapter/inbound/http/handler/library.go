package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	appLibrary "anthology-dav/internal/application/library"
	"anthology-dav/internal/application"
	"anthology-dav/internal/domain/shared"
)

type LibraryHandler struct {
	app *application.Application
}

func NewLibraryHandler(app *application.Application) *LibraryHandler {
	return &LibraryHandler{app: app}
}

func (h *LibraryHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-library-item",
		Method:      http.MethodGet,
		Path:        "/library/{id}",
		Summary:     "Get library item by ID",
		Tags:        []string{"Library"},
	}, h.getLibraryItem)

	huma.Register(api, huma.Operation{
		OperationID: "list-library",
		Method:      http.MethodGet,
		Path:        "/library",
		Summary:     "List library items",
		Tags:        []string{"Library"},
	}, h.listLibrary)

	huma.Register(api, huma.Operation{
		OperationID: "add-to-library",
		Method:      http.MethodPost,
		Path:        "/library",
		Summary:     "Add media to library",
		Tags:        []string{"Library"},
	}, h.addToLibrary)

	huma.Register(api, huma.Operation{
		OperationID: "remove-from-library",
		Method:      http.MethodDelete,
		Path:        "/library/{id}",
		Summary:     "Remove media from library",
		Tags:        []string{"Library"},
	}, h.removeFromLibrary)

	huma.Register(api, huma.Operation{
		OperationID: "set-preferred-provider",
		Method:      http.MethodPut,
		Path:        "/library/{id}/provider",
		Summary:     "Set preferred provider for library item",
		Tags:        []string{"Library"},
	}, h.setPreferredProvider)

	huma.Register(api, huma.Operation{
		OperationID: "get-watchlist",
		Method:      http.MethodGet,
		Path:        "/watchlist",
		Summary:     "Get watchlist items",
		Tags:        []string{"Library"},
	}, h.getWatchlist)

	huma.Register(api, huma.Operation{
		OperationID: "add-to-watchlist",
		Method:      http.MethodPost,
		Path:        "/watchlist",
		Summary:     "Add search query to watchlist",
		Tags:        []string{"Library"},
	}, h.addToWatchlist)

	huma.Register(api, huma.Operation{
		OperationID: "remove-from-watchlist",
		Method:      http.MethodDelete,
		Path:        "/watchlist/{id}",
		Summary:     "Remove search query from watchlist",
		Tags:        []string{"Library"},
	}, h.removeFromWatchlist)
}

type GetLibraryItemInput struct {
	ID string `path:"id" doc:"Library item ID" example:"movie:123"`
}

type GetLibraryItemOutput struct {
	Body *appLibrary.LibraryItemDTO
}

func (h *LibraryHandler) getLibraryItem(ctx context.Context, input *GetLibraryItemInput) (*GetLibraryItemOutput, error) {
	result, err := h.app.Queries.GetLibraryItem.Handle(ctx, appLibrary.GetLibraryItemQuery{ID: input.ID})
	if err != nil {
		return nil, huma.Error404NotFound("library item not found")
	}
	return &GetLibraryItemOutput{Body: &result}, nil
}

type ListLibraryInput struct {
	MediaType string `query:"media_type" enum:"movie,series,anime" doc:"Filter by media type" example:"movie"`
}

type ListLibraryOutput struct {
	Body []appLibrary.LibraryItemDTO
}

func (h *LibraryHandler) listLibrary(ctx context.Context, input *ListLibraryInput) (*ListLibraryOutput, error) {
	result, err := h.app.Queries.ListLibrary.Handle(ctx, appLibrary.ListLibraryQuery{MediaType: input.MediaType})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to list library")
	}
	return &ListLibraryOutput{Body: result}, nil
}

type AddToLibraryInput struct {
	Body struct {
		TMDBID        int    `json:"tmdb_id" required:"true" example:"123"`
		Title         string `json:"title" required:"true" example:"Inception"`
		OriginalTitle string `json:"original_title" example:"Inception"`
		Year          string `json:"year" example:"2010"`
		MediaType     string `json:"media_type" required:"true" enum:"movie,series,anime" example:"movie"`
		PosterURL     string `json:"poster_url" example:"https://image.tmdb.org/t/p/w500/..."`
		BackdropURL   string `json:"backdrop_url" example:"https://image.tmdb.org/t/p/w1280/..."`
		Overview      string `json:"overview" example:"A thief who steals corporate secrets..."`
		ProviderID    string `json:"provider_id" example:"webteizle"`
	}
}

type AddToLibraryOutput struct {
	Body struct {
		ID string `json:"id"`
	}
}

func (h *LibraryHandler) addToLibrary(ctx context.Context, input *AddToLibraryInput) (*struct{ ID string `json:"id"` }, error) {
	id, err := h.app.Commands.AddToUserLibrary.Handle(ctx, appLibrary.AddToLibraryCommand{
		TMDBID:        input.Body.TMDBID,
		Title:         input.Body.Title,
		OriginalTitle: input.Body.OriginalTitle,
		Year:          input.Body.Year,
		MediaType:     shared.MediaType(input.Body.MediaType),
		PosterURL:     input.Body.PosterURL,
		BackdropURL:   input.Body.BackdropURL,
		Overview:      input.Body.Overview,
		ProviderID:    shared.ProviderID(input.Body.ProviderID),
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to add to library")
	}
	return &struct{ ID string `json:"id"` }{ID: id}, nil
}

type RemoveFromLibraryInput struct {
	ID string `path:"id" doc:"Library item ID" example:"movie:123"`
}

type RemoveFromLibraryOutput struct{}

func (h *LibraryHandler) removeFromLibrary(ctx context.Context, input *RemoveFromLibraryInput) (*RemoveFromLibraryOutput, error) {
	_, err := h.app.Commands.RemoveFromUserLibrary.Handle(ctx, appLibrary.RemoveFromLibraryCommand{ID: input.ID})
	if err != nil {
		return nil, huma.Error404NotFound("library item not found")
	}
	return &RemoveFromLibraryOutput{}, nil
}

type SetPreferredProviderInput struct {
	ID   string `path:"id" doc:"Library item ID" example:"movie:123"`
	Body struct {
		ProviderID string `json:"provider_id" required:"true" example:"webteizle"`
	}
}

type SetPreferredProviderOutput struct{}

func (h *LibraryHandler) setPreferredProvider(ctx context.Context, input *SetPreferredProviderInput) (*SetPreferredProviderOutput, error) {
	_, err := h.app.Commands.SetUserPreferredProvider.Handle(ctx, appLibrary.SetPreferredProviderCommand{
		ID:         input.ID,
		ProviderID: shared.ProviderID(input.Body.ProviderID),
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to set preferred provider")
	}
	return &SetPreferredProviderOutput{}, nil
}

type GetWatchlistInput struct {
	ProviderID string `query:"provider_id" doc:"Filter by provider" example:"webteizle"`
}

type GetWatchlistOutput struct {
	Body []appLibrary.WatchlistItemDTO
}

func (h *LibraryHandler) getWatchlist(ctx context.Context, input *GetWatchlistInput) (*GetWatchlistOutput, error) {
	result, err := h.app.Queries.GetWatchlist.Handle(ctx, appLibrary.GetWatchlistQuery{ProviderID: input.ProviderID})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to get watchlist")
	}
	return &GetWatchlistOutput{Body: result}, nil
}

type AddToWatchlistInput struct {
	Body struct {
		Query      string `json:"query" required:"true" example:"Inception"`
		ProviderID string `json:"provider_id" example:"webteizle"`
	}
}

type AddToWatchlistOutput struct {
	Body struct {
		ID string `json:"id"`
	}
}

func (h *LibraryHandler) addToWatchlist(ctx context.Context, input *AddToWatchlistInput) (*struct{ ID string `json:"id"` }, error) {
	id, err := h.app.Commands.AddWatchlist.Handle(ctx, appLibrary.AddWatchlistCommand{
		Query:      input.Body.Query,
		ProviderID: shared.ProviderID(input.Body.ProviderID),
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to add to watchlist")
	}
	return &struct{ ID string `json:"id"` }{ID: id}, nil
}

type RemoveFromWatchlistInput struct {
	ID string `path:"id" doc:"Watchlist item ID" example:"wl-123"`
}

type RemoveFromWatchlistOutput struct{}

func (h *LibraryHandler) removeFromWatchlist(ctx context.Context, input *RemoveFromWatchlistInput) (*RemoveFromWatchlistOutput, error) {
	_, err := h.app.Commands.RemoveWatchlist.Handle(ctx, appLibrary.RemoveWatchlistCommand{ID: input.ID})
	if err != nil {
		return nil, huma.Error404NotFound("watchlist item not found")
	}
	return &RemoveFromWatchlistOutput{}, nil
}