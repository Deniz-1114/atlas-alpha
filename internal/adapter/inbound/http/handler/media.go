package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	appMedia "anthology-dav/internal/application/media"
	"anthology-dav/internal/application"
)

type MediaHandler struct {
	app *application.Application
}

func NewMediaHandler(app *application.Application) *MediaHandler {
	return &MediaHandler{app: app}
}

func (h *MediaHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-media",
		Method:      http.MethodGet,
		Path:        "/media/{id}",
		Summary:     "Get media item by ID",
		Tags:        []string{"Media"},
	}, h.getMedia)

	huma.Register(api, huma.Operation{
		OperationID: "list-media",
		Method:      http.MethodGet,
		Path:        "/media",
		Summary:     "List media items",
		Tags:        []string{"Media"},
	}, h.listMedia)

	huma.Register(api, huma.Operation{
		OperationID: "search-media",
		Method:      http.MethodGet,
		Path:        "/media/search",
		Summary:     "Search media",
		Tags:        []string{"Media"},
	}, h.searchMedia)

	huma.Register(api, huma.Operation{
		OperationID: "get-media-sources",
		Method:      http.MethodGet,
		Path:        "/media/{id}/sources",
		Summary:     "Get stream sources for media",
		Tags:        []string{"Media"},
	}, h.getMediaSources)
}

type GetMediaInput struct {
	ID string `path:"id" doc:"Media ID" example:"movie:123"`
}

type GetMediaOutput struct {
	Body *appMedia.MediaDTO
}

func (h *MediaHandler) getMedia(ctx context.Context, input *GetMediaInput) (*GetMediaOutput, error) {
	res, err := h.app.Queries.GetMedia.Handle(ctx, appMedia.GetMediaQuery{ID: input.ID})
	if err != nil {
		return nil, huma.Error404NotFound("media not found")
	}
	return &GetMediaOutput{Body: &res}, nil
}

type ListMediaInput struct {
	MediaType string `query:"media_type" doc:"Media type (movie, series, anime)" example:"movie"`
	Page      int    `query:"page" default:"1" minimum:"1" doc:"Page number"`
	PageSize  int    `query:"page_size" default:"20" minimum:"1" maximum:"100" doc:"Items per page"`
}

type ListMediaOutput struct {
	Body *appMedia.SearchResult
}

func (h *MediaHandler) listMedia(ctx context.Context, input *ListMediaInput) (*ListMediaOutput, error) {
	result, err := h.app.Queries.ListMedia.Handle(ctx, appMedia.ListMediaQuery{
		MediaType: input.MediaType,
		Page:      input.Page,
		PageSize:  input.PageSize,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to list media")
	}
	return &ListMediaOutput{Body: &result}, nil
}

type SearchMediaInput struct {
	Q         string `query:"q" doc:"Search query" example:"Inception"`
	Provider  string `query:"provider" doc:"Specific provider ID" example:"webteizle"`
	MediaType string `query:"media_type" doc:"Media type filter" example:"movie"`
	Page      int    `query:"page" default:"1" minimum:"1"`
	PageSize  int    `query:"page_size" default:"20" minimum:"1" maximum:"100"`
}

type SearchMediaOutput struct {
	Body *appMedia.SearchResult
}

func (h *MediaHandler) searchMedia(ctx context.Context, input *SearchMediaInput) (*SearchMediaOutput, error) {
	result, err := h.app.Queries.SearchMedia.Handle(ctx, appMedia.SearchMediaQuery{
		Query:     input.Q,
		Provider:  input.Provider,
		MediaType: input.MediaType,
		Page:      input.Page,
		PageSize:  input.PageSize,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("search failed")
	}
	return &SearchMediaOutput{Body: &result}, nil
}

type GetMediaSourcesInput struct {
	ID        string `path:"id" doc:"Media ID" example:"movie:123"`
	Season    int    `query:"season" doc:"Season number (for series)"`
	Episode   int    `query:"episode" doc:"Episode number (for series)"`
	Provider  string `query:"provider" doc:"Specific provider"`
}

type GetMediaSourcesOutput struct {
	Body []any
}

func (h *MediaHandler) getMediaSources(ctx context.Context, input *GetMediaSourcesInput) (*GetMediaSourcesOutput, error) {
	// This would call GetMediaSources query
	// For now return empty
	return &GetMediaSourcesOutput{Body: []any{}}, nil
}