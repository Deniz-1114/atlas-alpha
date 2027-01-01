package provider

import (
	"anthology-dav/internal/domain/shared"
)

type ProviderDTO struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	BaseURL     string         `json:"base_url"`
	Enabled     bool           `json:"enabled"`
	Priority    int            `json:"priority"`
	Categories  []string       `json:"categories"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
}

type CatalogResult struct {
	Items      []MediaItemDTO `json:"items"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	ProviderID string         `json:"provider_id"`
}

type MediaItemDTO struct {
	ID         string         `json:"id"`
	Title      string         `json:"title"`
	Year       string         `json:"year"`
	MediaType  shared.MediaType `json:"media_type"`
	PosterURL  string         `json:"poster_url"`
	ProviderID string         `json:"provider_id"`
}

type CatalogResultDTO struct {
	Primary    *ProviderStreamSource   `json:"primary"`
	Alternates []*ProviderStreamSource `json:"alternates"`
	Subtitles  []ProviderSubtitleDTO      `json:"subtitles"`
}

type ProviderStreamSource struct {
	Name      string         `json:"name"`
	Title     string         `json:"title"`
	URL       string         `json:"url"`
	Quality   string         `json:"quality"`
	Format    string         `json:"format"`
	IsHLS     bool           `json:"is_hls"`
	AudioType string         `json:"audio_type"`
	AudioLang string         `json:"audio_lang"`
	Headers   map[string]string `json:"headers,omitempty"`
	Subtitles []ProviderSubtitleDTO  `json:"subtitles,omitempty"`
}

type ProviderSubtitleDTO struct {
	ID       string `json:"id"`
	Language string `json:"language"`
	Label    string `json:"label"`
	Format   string `json:"format"`
	URL      string `json:"url"`
}

type ProviderSeasonDTO struct {
	Number   int                `json:"number"`
	Name     string             `json:"name"`
	Episodes []ProviderEpisodeDTO `json:"episodes"`
}

type ProviderEpisodeDTO struct {
	ID        string       `json:"id"`
	StreamID  string       `json:"stream_id"`
	Title     string       `json:"title"`
	Season    string       `json:"season"`
	Number    string       `json:"number"`
	Subtitles []ProviderSubtitleDTO `json:"subtitles"`
}

// ProviderStreamResultDTO holds the best selected stream (DTO version).
type ProviderStreamResultDTO struct {
	Primary    *ProviderStreamSource  `json:"primary"`
	Alternates []*ProviderStreamSource `json:"alternates"`
	Subtitles  []ProviderSubtitleDTO  `json:"subtitles"`
}

// MediaDetail represents full metadata for a media item (DTO version).
type MediaDetail struct {
	Item      MediaItemDTO       `json:"item"`
	Seasons   []ProviderSeasonDTO `json:"seasons"`
	StreamID  string             `json:"stream_id"`
	Subtitles []ProviderSubtitleDTO      `json:"subtitles"`
}