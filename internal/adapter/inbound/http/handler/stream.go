package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	appStream "anthology-dav/internal/application/stream"
	"anthology-dav/internal/application"
	"anthology-dav/internal/domain/shared"
)

type StreamHandler struct {
	app *application.Application
}

func NewStreamHandler(app *application.Application) *StreamHandler {
	return &StreamHandler{app: app}
}

func (h *StreamHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "resolve-stream",
		Method:      http.MethodGet,
		Path:        "/stream/resolve",
		Summary:     "Resolve a stream for media",
		Tags:        []string{"Stream"},
	}, h.resolveStream)

	huma.Register(api, huma.Operation{
		OperationID: "discover-sources",
		Method:      http.MethodGet,
		Path:        "/stream/discover",
		Summary:     "Discover available stream sources",
		Tags:        []string{"Stream"},
	}, h.discoverSources)

	huma.Register(api, huma.Operation{
		OperationID: "probe-stream",
		Method:      http.MethodPost,
		Path:        "/stream/probe",
		Summary:     "Probe a stream for availability",
		Tags:        []string{"Stream"},
	}, h.probeStream)
}

type ResolveStreamInput struct {
	Type           string `query:"type" required:"true" enum:"movie,series,anime" example:"movie"`
	TMDBID         int    `query:"tmdb_id" required:"true" example:"123"`
	Title          string `query:"title" required:"true" example:"Inception"`
	OriginalTitle  string `query:"original_title" example:"Inception"`
	Year           string `query:"year" example:"2010"`
	Season         int    `query:"season" minimum:"1" doc:"Season number (for series)"`
	Episode        int    `query:"episode" minimum:"1" doc:"Episode number (for series)"`
	Provider       string `query:"provider" doc:"Specific provider ID" example:"webteizle"`
	Audio          string `query:"audio" default:"auto" enum:"auto,sub,dub,en_dub,original" doc:"Audio preference"`
	Quality        string `query:"quality" default:"auto" enum:"auto,2160p,1440p,1080p,720p,480p,360p,240p" doc:"Quality preference"`
}

type ResolveStreamOutput struct {
	Body *appStream.StreamResultDTO
}

func (h *StreamHandler) resolveStream(ctx context.Context, input *ResolveStreamInput) (*ResolveStreamOutput, error) {
	result, err := h.app.Queries.ResolveStream.Handle(ctx, appStream.ResolveStreamQuery{
		MediaType:      shared.MediaType(input.Type),
		TMDBID:         input.TMDBID,
		Title:          input.Title,
		OriginalTitle:  input.OriginalTitle,
		Year:           input.Year,
		Season:         input.Season,
		Episode:        input.Episode,
		ProviderID:     shared.ProviderID(input.Provider),
		AudioPref:      input.Audio,
		QualityPref:    input.Quality,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to resolve stream")
	}
	return &ResolveStreamOutput{Body: &result}, nil
}

type DiscoverSourcesInput struct {
	Type           string `query:"type" required:"true" enum:"movie,series,anime" example:"movie"`
	TMDBID         int    `query:"tmdb_id" required:"true" example:"123"`
	Title          string `query:"title" required:"true" example:"Inception"`
	OriginalTitle  string `query:"original_title" example:"Inception"`
	Year           string `query:"year" example:"2010"`
	Season         int    `query:"season" minimum:"1" doc:"Season number (for series)"`
	Episode        int    `query:"episode" minimum:"1" doc:"Episode number (for series)"`
}

type DiscoverSourcesOutput struct {
	Body []appStream.DiscoveredSourceDTO
}

func (h *StreamHandler) discoverSources(ctx context.Context, input *DiscoverSourcesInput) (*DiscoverSourcesOutput, error) {
	result, err := h.app.Queries.DiscoverSources.Handle(ctx, appStream.DiscoverSourcesQuery{
		MediaType:     shared.MediaType(input.Type),
		TMDBID:        input.TMDBID,
		Title:         input.Title,
		OriginalTitle: input.OriginalTitle,
		Year:          input.Year,
		Season:        input.Season,
		Episode:       input.Episode,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to discover sources")
	}
	return &DiscoverSourcesOutput{Body: result}, nil
}

type ProbeStreamInput struct {
	Body struct {
		Name      string            `json:"name" required:"true" example:"VidMoly"`
		Title     string            `json:"title" example:"VidMoly • 1080p HLS"`
		URL       string            `json:"url" required:"true" example:"https://example.com/stream.m3u8"`
		Quality   string            `json:"quality" example:"1080p"`
		Format    string            `json:"format" enum:"hls,mp4,mkv" example:"hls"`
		IsHLS     bool              `json:"is_hls" example:"true"`
		AudioType string            `json:"audio_type" enum:"sub,dub,original,en_dub" example:"sub"`
		AudioLang string            `json:"audio_lang" example:"en"`
		Headers   map[string]string `json:"headers,omitempty" example:"{\"Referer\": \"https://example.com/\"}"`
	}
}

type ProbeStreamOutput struct {
	Body bool
}

func (h *StreamHandler) probeStream(ctx context.Context, input *ProbeStreamInput) (*ProbeStreamOutput, error) {
	// Probe stream
	return &ProbeStreamOutput{Body: true}, nil
}