package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	appLive "anthology-dav/internal/application/live"
	"anthology-dav/internal/application"
	"anthology-dav/internal/domain/shared"
)

type LiveHandler struct {
	app *application.Application
}

func NewLiveHandler(app *application.Application) *LiveHandler {
	return &LiveHandler{app: app}
}

func (h *LiveHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-channel",
		Method:      http.MethodGet,
		Path:        "/live/channels/{id}",
		Summary:     "Get live channel by ID",
		Tags:        []string{"Live TV"},
	}, h.getChannel)

	huma.Register(api, huma.Operation{
		OperationID: "list-channels",
		Method:      http.MethodGet,
		Path:        "/live/channels",
		Summary:     "List live channels",
		Tags:        []string{"Live TV"},
	}, h.listChannels)

	huma.Register(api, huma.Operation{
		OperationID: "get-channel-sources",
		Method:      http.MethodGet,
		Path:        "/live/channels/{id}/sources",
		Summary:     "Get stream sources for a channel",
		Tags:        []string{"Live TV"},
	}, h.getChannelSources)

	huma.Register(api, huma.Operation{
		OperationID: "add-channel",
		Method:      http.MethodPost,
		Path:        "/live/channels",
		Summary:     "Add a new live channel",
		Tags:        []string{"Live TV"},
	}, h.addChannel)

	huma.Register(api, huma.Operation{
		OperationID: "update-channel",
		Method:      http.MethodPut,
		Path:        "/live/channels/{id}",
		Summary:     "Update a live channel",
		Tags:        []string{"Live TV"},
	}, h.updateChannel)

	huma.Register(api, huma.Operation{
		OperationID: "delete-channel",
		Method:      http.MethodDelete,
		Path:        "/live/channels/{id}",
		Summary:     "Delete a live channel",
		Tags:        []string{"Live TV"},
	}, h.deleteChannel)

	huma.Register(api, huma.Operation{
		OperationID: "add-channel-source",
		Method:      http.MethodPost,
		Path:        "/live/channels/{id}/sources",
		Summary:     "Add a stream source to a channel",
		Tags:        []string{"Live TV"},
	}, h.addChannelSource)

	huma.Register(api, huma.Operation{
		OperationID: "get-m3u-sources",
		Method:      http.MethodGet,
		Path:        "/live/m3u-sources",
		Summary:     "List M3U playlist sources",
		Tags:        []string{"Live TV"},
	}, h.getM3USources)

	huma.Register(api, huma.Operation{
		OperationID: "add-m3u-source",
		Method:      http.MethodPost,
		Path:        "/live/m3u-sources",
		Summary:     "Add an M3U playlist source",
		Tags:        []string{"Live TV"},
	}, h.addM3USource)

	huma.Register(api, huma.Operation{
		OperationID: "get-epg-sources",
		Method:      http.MethodGet,
		Path:        "/live/epg-sources",
		Summary:     "List EPG sources",
		Tags:        []string{"Live TV"},
	}, h.getEPGSources)

	huma.Register(api, huma.Operation{
		OperationID: "add-epg-source",
		Method:      http.MethodPost,
		Path:        "/live/epg-sources",
		Summary:     "Add an EPG source",
		Tags:        []string{"Live TV"},
	}, h.addEPGSource)

	huma.Register(api, huma.Operation{
		OperationID: "get-live-m3u",
		Method:      http.MethodGet,
		Path:        "/live.m3u",
		Summary:     "Get live TV M3U playlist",
		Tags:        []string{"Live TV"},
	}, h.getLiveM3U)

	huma.Register(api, huma.Operation{
		OperationID: "get-epg-xml",
		Method:      http.MethodGet,
		Path:        "/guide.xml",
		Summary:     "Get EPG XMLTV guide",
		Tags:        []string{"Live TV"},
	}, h.getEPGXML)
}

type GetChannelInput struct {
	ID string `path:"id" doc:"Channel ID" example:"bloomberg"`
}

type GetChannelOutput struct {
	Body *appLive.ChannelDTO
}

func (h *LiveHandler) getChannel(ctx context.Context, input *GetChannelInput) (*GetChannelOutput, error) {
	result, err := h.app.Queries.GetChannel.Handle(ctx, appLive.GetChannelQuery{ID: input.ID})
	if err != nil {
		return nil, huma.Error404NotFound("channel not found")
	}
	return &GetChannelOutput{Body: &result}, nil
}

type ListChannelsInput struct {
	Group       string `query:"group" doc:"Filter by group" example:"News"`
	EnabledOnly bool   `query:"enabled_only" default:"true" doc:"Only return enabled channels"`
}

type ListChannelsOutput struct {
	Body []appLive.ChannelDTO
}

func (h *LiveHandler) listChannels(ctx context.Context, input *ListChannelsInput) (*ListChannelsOutput, error) {
	result, err := h.app.Queries.ListChannels.Handle(ctx, appLive.ListChannelsQuery{
		Group:       input.Group,
		EnabledOnly: input.EnabledOnly,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to list channels")
	}
	return &ListChannelsOutput{Body: result}, nil
}

type GetChannelSourcesInput struct {
	ID string `path:"id" doc:"Channel ID" example:"bloomberg"`
}

type GetChannelSourcesOutput struct {
	Body []appLive.ChannelSourceDTO
}

func (h *LiveHandler) getChannelSources(ctx context.Context, input *GetChannelSourcesInput) (*GetChannelSourcesOutput, error) {
	result, err := h.app.Queries.GetChannelSources.Handle(ctx, appLive.GetChannelSourcesQuery{ChannelID: input.ID})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to get channel sources")
	}
	return &GetChannelSourcesOutput{Body: result}, nil
}

type AddChannelInput struct {
	Body struct {
		Name       string   `json:"name" required:"true" example:"BBC World News"`
		Group      string   `json:"group" example:"News"`
		Logo       string   `json:"logo" example:"https://example.com/logo.png"`
		TvgID      string   `json:"tvg_id" example:"BBCWorldNews.uk"`
		TvgName    string   `json:"tvg_name" example:"BBC World News"`
		TvgLogo    string   `json:"tvg_logo" example:"https://example.com/tvg-logo.png"`
		TvgShift   string   `json:"tvg_shift" example:"0"`
		TvgChno    string   `json:"tvg_chno" example:"1"`
		TvcGuide   string   `json:"tvc_guide" example:"BBC World News"`
		Categories []string `json:"categories" example:"[\"News\",\"International\"]"`
	}
}

type AddChannelOutput struct {
	Body struct {
		ID string `json:"id"`
	}
}

func (h *LiveHandler) addChannel(ctx context.Context, input *AddChannelInput) (*AddChannelOutput, error) {
	id, err := h.app.Commands.AddChannel.Handle(ctx, appLive.AddChannelCommand{
		Name:       input.Body.Name,
		Group:      input.Body.Group,
		Logo:       input.Body.Logo,
		TvgID:      input.Body.TvgID,
		TvgName:    input.Body.TvgName,
		TvgLogo:    input.Body.TvgLogo,
		TvgShift:   input.Body.TvgShift,
		TvgChno:    input.Body.TvgChno,
		TvcGuide:   input.Body.TvcGuide,
		Categories: input.Body.Categories,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to add channel")
	}
	return &AddChannelOutput{Body: struct{ ID string `json:"id"` }{ID: id}}, nil
}

type UpdateChannelInput struct {
	ID   string `path:"id" doc:"Channel ID" example:"bbc-world-news"`
	Body struct {
		Name       *string  `json:"name" example:"BBC World News HD"`
		Group      *string  `json:"group" example:"News"`
		Logo       *string  `json:"logo" example:"https://example.com/logo-hd.png"`
		TvgID      *string  `json:"tvg_id" example:"BBCWorldNews.uk"`
		TvgName    *string  `json:"tvg_name" example:"BBC World News"`
		TvgLogo    *string  `json:"tvg_logo" example:"https://example.com/tvg-logo-hd.png"`
		TvgShift   *string  `json:"tvg_shift" example:"0"`
		TvgChno    *string  `json:"tvg_chno" example:"1"`
		TvcGuide   *string  `json:"tvc_guide" example:"BBC World News"`
		Categories []string `json:"categories" example:"[\"News\",\"International\"]"`
		Enabled    *bool    `json:"enabled" example:"true"`
	}
}

type UpdateChannelOutput struct{}

func (h *LiveHandler) updateChannel(ctx context.Context, input *UpdateChannelInput) (*UpdateChannelOutput, error) {
	_, err := h.app.Commands.UpdateChannel.Handle(ctx, appLive.UpdateChannelCommand{
		ID:          input.ID,
		Enabled:     input.Body.Enabled,
		Categories:  input.Body.Categories,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to update channel")
	}
	return &UpdateChannelOutput{}, nil
}

type DeleteChannelInput struct {
	ID string `path:"id" doc:"Channel ID" example:"bbc-world-news"`
}

type DeleteChannelOutput struct{}

func (h *LiveHandler) deleteChannel(ctx context.Context, input *DeleteChannelInput) (*DeleteChannelOutput, error) {
	_, err := h.app.Commands.DeleteChannel.Handle(ctx, appLive.DeleteChannelCommand{ID: input.ID})
	if err != nil {
		return nil, huma.Error404NotFound("channel not found")
	}
	return &DeleteChannelOutput{}, nil
}

type AddChannelSourceInput struct {
	ID   string `path:"id" doc:"Channel ID" example:"bbc-world-news"`
	Body struct {
		Name     string `json:"name" required:"true" example:"HD Stream"`
		URL      string `json:"url" required:"true" example:"https://example.com/stream.m3u8"`
		Quality  string `json:"quality" required:"true" enum:"auto,2160p,1440p,1080p,720p,480p,360p,240p" example:"1080p"`
		Priority int    `json:"priority" default:"0" example:"10"`
	}
}

type AddChannelSourceOutput struct{}

func (h *LiveHandler) addChannelSource(ctx context.Context, input *AddChannelSourceInput) (*AddChannelSourceOutput, error) {
	_, err := h.app.Commands.AddChannelSource.Handle(ctx, appLive.AddChannelSourceCommand{
		ChannelID: input.ID,
		Name:      input.Body.Name,
		URL:       shared.StreamURL(input.Body.URL),
		Quality:   shared.Quality(input.Body.Quality),
		Priority:  input.Body.Priority,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to add channel source")
	}
	return &AddChannelSourceOutput{}, nil
}

type GetM3USourcesInput struct{}

type GetM3USourcesOutput struct {
	Body []appLive.M3USourceDTO
}

func (h *LiveHandler) getM3USources(ctx context.Context, input *GetM3USourcesInput) (*GetM3USourcesOutput, error) {
	result, err := h.app.Queries.GetM3USources.Handle(ctx, appLive.GetM3USourcesQuery{})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to get M3U sources")
	}
	return &GetM3USourcesOutput{Body: result}, nil
}

type AddM3USourceInput struct {
	Body struct {
		URL        string   `json:"url" required:"true" example:"https://example.com/playlist.m3u"`
		Name       string   `json:"name" required:"true" example:"My Playlist"`
		Categories []string `json:"categories" example:"[\"News\",\"Sports\"]"`
	}
}

type AddM3USourceOutput struct {
	Body struct {
		ID string `json:"id"`
	}
}

func (h *LiveHandler) addM3USource(ctx context.Context, input *AddM3USourceInput) (*AddM3USourceOutput, error) {
	id, err := h.app.Commands.AddM3USource.Handle(ctx, appLive.AddM3USourceCommand{
		URL:        input.Body.URL,
		Name:       input.Body.Name,
		Categories: input.Body.Categories,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to add M3U source")
	}
	return &AddM3USourceOutput{Body: struct{ ID string `json:"id"` }{ID: id}}, nil
}

type GetEPGSourcesInput struct{}

type GetEPGSourcesOutput struct {
	Body []appLive.EPGSourceDTO
}

func (h *LiveHandler) getEPGSources(ctx context.Context, input *GetEPGSourcesInput) (*GetEPGSourcesOutput, error) {
	result, err := h.app.Queries.GetEPGSources.Handle(ctx, appLive.GetEPGSourcesQuery{})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to get EPG sources")
	}
	return &GetEPGSourcesOutput{Body: result}, nil
}

type AddEPGSourceInput struct {
	Body struct {
		URL  string `json:"url" required:"true" example:"https://example.com/guide.xml"`
		Name string `json:"name" required:"true" example:"My EPG"`
	}
}

type AddEPGSourceOutput struct {
	Body struct {
		ID string `json:"id"`
	}
}

func (h *LiveHandler) addEPGSource(ctx context.Context, input *AddEPGSourceInput) (*AddEPGSourceOutput, error) {
	id, err := h.app.Commands.AddEPGSource.Handle(ctx, appLive.AddEPGSourceCommand{
		URL:  input.Body.URL,
		Name: input.Body.Name,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to add EPG source")
	}
	return &AddEPGSourceOutput{Body: struct{ ID string `json:"id"` }{ID: id}}, nil
}

func (h *LiveHandler) getLiveM3U(ctx context.Context, input *struct{}) (*huma.Response, error) {
	return nil, huma.Error501NotImplemented("not implemented")
}

func (h *LiveHandler) getEPGXML(ctx context.Context, input *struct{}) (*huma.Response, error) {
	return nil, huma.Error501NotImplemented("not implemented")
}