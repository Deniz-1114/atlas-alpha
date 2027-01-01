package media

import (
	"anthology-dav/internal/domain/shared"
)

// MediaDTO is the read-model output for media items.
type MediaDTO struct {
	ID               string              `json:"id"`
	TMDBID           int                 `json:"tmdb_id"`
	Title            string              `json:"title"`
	OriginalTitle    string              `json:"original_title"`
	Year             string              `json:"year"`
	MediaType        shared.MediaType    `json:"media_type"`
	PosterURL        string              `json:"poster_url"`
	BackdropURL      string              `json:"backdrop_url"`
	Overview         string              `json:"overview"`
	Genres           []string            `json:"genres"`
	SelectedProvider string              `json:"selected_provider"`
	WorkingProviders []string            `json:"working_providers"`
	Seasons          []SeasonDTO         `json:"seasons,omitempty"`
	Episodes         []EpisodeDTO        `json:"episodes,omitempty"`
	CreatedAt        string              `json:"created_at"`
	UpdatedAt        string              `json:"updated_at"`
	ProviderID       string              `json:"provider_id,omitempty"`
}

type SeasonDTO struct {
	Number       string   `json:"number"`
	Name         string   `json:"name"`
	EpisodeCount int      `json:"episode_count"`
	Episodes     []EpisodeDTO `json:"episodes,omitempty"`
}

type EpisodeDTO struct {
	ID        string   `json:"id"`
	StreamID  string   `json:"stream_id"`
	Title     string   `json:"title"`
	Season    string   `json:"season"`
	Number    string   `json:"number"`
	Subtitles []MediaSubtitleDTO `json:"subtitles,omitempty"`
}

type MediaSubtitleDTO struct {
	ID       string `json:"id"`
	Language string `json:"language"`
	Label    string `json:"label"`
	Format   string `json:"format"`
	URL      string `json:"url"`
}

// SearchResult represents a search result.
type SearchResult struct {
	Items      []MediaDTO `json:"items"`
	Total      int        `json:"total"`
	Page       int        `json:"page"`
	PageSize   int        `json:"page_size"`
	ProviderID string     `json:"provider_id,omitempty"`
}