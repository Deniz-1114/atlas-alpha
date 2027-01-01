package media

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"anthology-dav/internal/domain/shared"
)

// MediaItem represents a movie, series, or anime in the library.
type MediaItem struct {
	id            shared.MediaID
	tmdbID        int
	title         string
	originalTitle string
	year          string
	mediaType     shared.MediaType
	posterURL     string
	backdropURL   string
	overview      string
	genres        []string
	selectedProvider shared.ProviderID
	workingProviders []shared.ProviderID
	seasons       []*Season
	episodes      []*Episode
	createdAt     time.Time
	updatedAt     time.Time
}

// NewMediaItem creates a new MediaItem.
func NewMediaItem(tmdbID int, title, originalTitle, year string, mediaType shared.MediaType, posterURL, backdropURL, overview string, genres []string) (*MediaItem, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("title is required")
	}
	if tmdbID <= 0 {
		return nil, errors.New("valid TMDB ID is required")
	}
	if mediaType != shared.MediaTypeMovie && mediaType != shared.MediaTypeSeries && mediaType != shared.MediaTypeAnime {
		return nil, errors.New("invalid media type")
	}
	now := time.Now()
	return &MediaItem{
		id:             shared.MediaID(fmt.Sprintf("%s:%d", mediaType, tmdbID)),
		tmdbID:         tmdbID,
		title:          title,
		originalTitle:  strings.TrimSpace(originalTitle),
		year:           strings.TrimSpace(year),
		mediaType:      mediaType,
		posterURL:      strings.TrimSpace(posterURL),
		backdropURL:    strings.TrimSpace(backdropURL),
		overview:       strings.TrimSpace(overview),
		genres:         genres,
		createdAt:      now,
		updatedAt:      now,
	}, nil
}

// Reconstitute rebuilds a MediaItem from persistence.
func Reconstitute(
	id shared.MediaID,
	tmdbID int,
	title, originalTitle, year string,
	mediaType shared.MediaType,
	posterURL, backdropURL, overview string,
	genres []string,
	selectedProvider shared.ProviderID,
	workingProviders []shared.ProviderID,
	seasons []*Season,
	episodes []*Episode,
	createdAt, updatedAt time.Time,
) *MediaItem {
	return &MediaItem{
		id:               id,
		tmdbID:           tmdbID,
		title:            title,
		originalTitle:    originalTitle,
		year:             year,
		mediaType:        mediaType,
		posterURL:        posterURL,
		backdropURL:      backdropURL,
		overview:         overview,
		genres:           genres,
		selectedProvider: selectedProvider,
		workingProviders: workingProviders,
		seasons:          seasons,
		episodes:         episodes,
		createdAt:        createdAt,
		updatedAt:        updatedAt,
	}
}

func (m *MediaItem) ID() shared.MediaID                  { return m.id }
func (m *MediaItem) TMDBID() int                         { return m.tmdbID }
func (m *MediaItem) Title() string                       { return m.title }
func (m *MediaItem) OriginalTitle() string               { return m.originalTitle }
func (m *MediaItem) Year() string                        { return m.year }
func (m *MediaItem) MediaType() shared.MediaType         { return m.mediaType }
func (m *MediaItem) PosterURL() string                   { return m.posterURL }
func (m *MediaItem) BackdropURL() string                 { return m.backdropURL }
func (m *MediaItem) Overview() string                    { return m.overview }
func (m *MediaItem) Genres() []string                    { return m.genres }
func (m *MediaItem) SelectedProvider() shared.ProviderID { return m.selectedProvider }
func (m *MediaItem) WorkingProviders() []shared.ProviderID { return m.workingProviders }
func (m *MediaItem) Seasons() []*Season                  { return m.seasons }
func (m *MediaItem) Episodes() []*Episode                { return m.episodes }
func (m *MediaItem) CreatedAt() time.Time                { return m.createdAt }
func (m *MediaItem) UpdatedAt() time.Time                { return m.updatedAt }

// SetSelectedProvider sets the preferred provider.
func (m *MediaItem) SetSelectedProvider(providerID shared.ProviderID) {
	m.selectedProvider = providerID
	m.updatedAt = time.Now()
}

// AddWorkingProvider adds a verified working provider.
func (m *MediaItem) AddWorkingProvider(providerID shared.ProviderID) {
	for _, p := range m.workingProviders {
		if p == providerID {
			return
		}
	}
	m.workingProviders = append(m.workingProviders, providerID)
	m.updatedAt = time.Now()
}

// SetSeasons sets the seasons for series.
func (m *MediaItem) SetSeasons(seasons []*Season) {
	m.seasons = seasons
	m.updatedAt = time.Now()
}

// SetEpisodes sets the episodes for movies/series.
func (m *MediaItem) SetEpisodes(episodes []*Episode) {
	m.episodes = episodes
	m.updatedAt = time.Now()
}

// IsMovie checks if this is a movie.
func (m *MediaItem) IsMovie() bool {
	return m.mediaType == shared.MediaTypeMovie
}

// IsSeries checks if this is a series.
func (m *MediaItem) IsSeries() bool {
	return m.mediaType == shared.MediaTypeSeries || m.mediaType == shared.MediaTypeAnime
}

// Season represents a TV series season.
type Season struct {
	number      shared.SeasonNumber
	name        string
	episodeCount int
	episodes    []*Episode
}

func (s *Season) Number() shared.SeasonNumber { return s.number }
func (s *Season) Name() string                { return s.name }
func (s *Season) EpisodeCount() int           { return s.episodeCount }
func (s *Season) Episodes() []*Episode        { return s.episodes }

// NewSeason creates a new Season.
func NewSeason(number shared.SeasonNumber, name string, episodeCount int, episodes []*Episode) *Season {
	return &Season{
		number:       number,
		name:         name,
		episodeCount: episodeCount,
		episodes:     episodes,
	}
}

// Episode represents a single episode or movie playable entry.
type Episode struct {
	id        shared.EpisodeID
	streamID  string
	title     string
	season    shared.SeasonNumber
	number    shared.EpisodeNumber
	subtitles []shared.Subtitle
}

func (e *Episode) ID() shared.EpisodeID         { return e.id }
func (e *Episode) StreamID() string             { return e.streamID }
func (e *Episode) Title() string                { return e.title }
func (e *Episode) Season() shared.SeasonNumber  { return e.season }
func (e *Episode) Number() shared.EpisodeNumber { return e.number }
func (e *Episode) Subtitles() []shared.Subtitle { return e.subtitles }

// NewEpisode creates a new Episode.
func NewEpisode(id, streamID, title string, season shared.SeasonNumber, number shared.EpisodeNumber) *Episode {
	return &Episode{
		id:        shared.EpisodeID(id),
		streamID:  streamID,
		title:     title,
		season:    season,
		number:    number,
		subtitles: nil,
	}
}

// SetSubtitles sets the subtitles for this episode.
func (e *Episode) SetSubtitles(subs []shared.Subtitle) {
	e.subtitles = subs
}

// MediaRepository defines persistence operations for media items.
type MediaRepository interface {
	Save(ctx shared.Context, item *MediaItem) error
	FindByID(ctx shared.Context, id shared.MediaID) (*MediaItem, error)
	FindByTMDBID(ctx shared.Context, mediaType shared.MediaType, tmdbID int) (*MediaItem, error)
	FindAll(ctx shared.Context, mediaType shared.MediaType) ([]*MediaItem, error)
	FindByType(ctx shared.Context, mediaType shared.MediaType) ([]*MediaItem, error)
	Delete(ctx shared.Context, id shared.MediaID) error
}

//go:generate mockgen -source=entity.go -destination=mocks/mock_media.go -package=mocks