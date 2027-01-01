package provider

import (
	"context"
	"errors"
	"strings"
	"time"

	"anthology-dav/internal/domain/shared"
)

// Provider represents a media content provider.
type Provider struct {
	id          shared.ProviderID
	name        string
	baseURL     string
	enabled     bool
	priority    int
	categories  []string
	createdAt   time.Time
	updatedAt   time.Time
}

// NewProvider creates a new Provider.
func NewProvider(name, baseURL string, priority int, categories []string) (*Provider, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("provider name is required")
	}
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return nil, errors.New("provider base URL is required")
	}
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		return nil, errors.New("base URL must start with http:// or https://")
	}
	if priority < 0 {
		priority = 0
	}
	now := time.Now()
	return &Provider{
		id:         shared.ProviderID(strings.ToLower(strings.ReplaceAll(name, " ", "-"))),
		name:       name,
		baseURL:    strings.TrimRight(baseURL, "/"),
		enabled:    true,
		priority:   priority,
		categories: categories,
		createdAt:  now,
		updatedAt:  now,
	}, nil
}

// Reconstitute rebuilds a Provider from persistence.
func Reconstitute(
	id shared.ProviderID,
	name, baseURL string,
	enabled bool,
	priority int,
	categories []string,
	createdAt, updatedAt time.Time,
) *Provider {
	return &Provider{
		id:         id,
		name:       name,
		baseURL:    baseURL,
		enabled:    enabled,
		priority:   priority,
		categories: categories,
		createdAt:  createdAt,
		updatedAt:  updatedAt,
	}
}

func (p *Provider) ID() shared.ProviderID     { return p.id }
func (p *Provider) Name() string              { return p.name }
func (p *Provider) BaseURL() string           { return p.baseURL }
func (p *Provider) Enabled() bool             { return p.enabled }
func (p *Provider) Priority() int             { return p.priority }
func (p *Provider) Categories() []string      { return p.categories }
func (p *Provider) CreatedAt() time.Time      { return p.createdAt }
func (p *Provider) UpdatedAt() time.Time      { return p.updatedAt }

// SetEnabled enables or disables the provider.
func (p *Provider) SetEnabled(enabled bool) {
	p.enabled = enabled
	p.updatedAt = time.Now()
}

// SetPriority updates the provider priority.
func (p *Provider) SetPriority(priority int) {
	if priority < 0 {
		priority = 0
	}
	p.priority = priority
	p.updatedAt = time.Now()
}

// SetBaseURL updates the provider base URL.
func (p *Provider) SetBaseURL(baseURL string) error {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return errors.New("base URL is required")
	}
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		return errors.New("base URL must start with http:// or https://")
	}
	p.baseURL = strings.TrimRight(baseURL, "/")
	p.updatedAt = time.Now()
	return nil
}

// SetCategories updates the provider categories.
func (p *Provider) SetCategories(categories []string) {
	p.categories = categories
	p.updatedAt = time.Now()
}

// IsCategoryMatch checks if the provider matches the given category.
func (p *Provider) IsCategoryMatch(category string) bool {
	if len(p.categories) == 0 {
		return true // uncategorized providers match everything
	}
	cat := strings.ToLower(category)
	for _, c := range p.categories {
		if strings.EqualFold(c, cat) {
			return true
		}
	}
	return false
}

// MediaItem represents a catalog item from a provider.
type MediaItem struct {
	id          shared.MediaID
	title       string
	year        string
	mediaType   shared.MediaType
	posterURL   string
	description string
	providerID  shared.ProviderID
	providerURL string
}

// NewMediaItem creates a new MediaItem.
func NewMediaItem(id, title, year string, mediaType shared.MediaType, providerID shared.ProviderID, providerURL string) *MediaItem {
	return &MediaItem{
		id:          shared.MediaID(id),
		title:       strings.TrimSpace(title),
		year:        strings.TrimSpace(year),
		mediaType:   mediaType,
		providerID:  providerID,
		providerURL: strings.TrimSpace(providerURL),
	}
}

func (m *MediaItem) ID() shared.MediaID          { return m.id }
func (m *MediaItem) Title() string               { return m.title }
func (m *MediaItem) Year() string                { return m.year }
func (m *MediaItem) MediaType() shared.MediaType { return m.mediaType }
func (m *MediaItem) PosterURL() string           { return m.posterURL }
func (m *MediaItem) Description() string         { return m.description }
func (m *MediaItem) ProviderID() shared.ProviderID { return m.providerID }
func (m *MediaItem) ProviderURL() string         { return m.providerURL }

// SetPosterURL sets the poster URL.
func (m *MediaItem) SetPosterURL(url string) {
	m.posterURL = strings.TrimSpace(url)
}

// SetDescription sets the description.
func (m *MediaItem) SetDescription(desc string) {
	m.description = strings.TrimSpace(desc)
}

// StreamSource represents a resolved stream source.
type StreamSource struct {
	Name       string
	Title      string
	URL        shared.StreamURL
	Quality    shared.Quality
	Format     shared.StreamFormat
	IsHLS      bool
	AudioType  shared.AudioType
	AudioLang  string
	Headers    map[string]string
	Subtitles  []Subtitle
}

// NewStreamSource creates a new StreamSource.
func NewStreamSource(name, title string, url shared.StreamURL, quality shared.Quality, format shared.StreamFormat) *StreamSource {
	return &StreamSource{
		Name:      name,
		Title:     title,
		URL:       url,
		Quality:   quality,
		Format:    format,
		IsHLS:     format == shared.StreamFormatHLS,
		Headers:   make(map[string]string),
		Subtitles: nil,
	}
}


// SetAudioType sets the audio type.
func (s *StreamSource) SetAudioType(at shared.AudioType) {
	s.AudioType = at
}

// SetAudioLang sets the audio language.
func (s *StreamSource) SetAudioLang(lang string) {
	s.AudioLang = lang
}

// AddHeader adds a header.
func (s *StreamSource) AddHeader(key, value string) {
	s.Headers[key] = value
}

// SetSubtitles sets the subtitles.
func (s *StreamSource) SetSubtitles(subs []Subtitle) {
	s.Subtitles = subs
}

// Subtitle represents a subtitle track.
type Subtitle struct {
	ID       string
	Language string
	Label    string
	Format   string
	URL      string
	Headers  map[string]string
}


// NewSubtitle creates a new Subtitle.
func NewSubtitle(id, language, label, format, url string, headers map[string]string) Subtitle {
	return Subtitle{
		ID:       id,
		Language: language,
		Label:    label,
		Format:   format,
		URL:      url,
		Headers:  headers,
	}
}

// StreamResult holds the best selected stream.
type StreamResult struct {
	Primary    *StreamSource
	Alternates []*StreamSource
	Subtitles  []Subtitle
}

// NewStreamResult creates a new StreamResult.
func NewStreamResult(primary *StreamSource, alternates []*StreamSource, subtitles []Subtitle) (*StreamResult, error) {
	if primary == nil {
		return nil, errors.New("primary stream source is required")
	}
	return &StreamResult{
		Primary:    primary,
		Alternates: alternates,
		Subtitles:  subtitles,
	}, nil
}

// Provider interface that all providers must implement.
type ProviderInterface interface {
	ID() shared.ProviderID
	Name() string
	GetCatalog(ctx Context, page int) ([]*MediaItem, error)
	Search(ctx Context, query string) ([]*MediaItem, error)
	GetDetails(ctx Context, mediaID string) (*MediaDetail, error)
	GetEpisodes(ctx Context, mediaID string, season int) ([]*Episode, error)
	ResolveStream(ctx Context, streamID string) (*StreamResult, error)
}

// Context is an alias for context.Context to avoid importing context in domain.
type Context = context.Context

// Episode represents a playable episode/movie.
type Episode struct {
	ID        shared.EpisodeID
	StreamID  string
	Title     string
	Season    shared.SeasonNumber
	Number    shared.EpisodeNumber
	Subtitles []Subtitle
}


// NewEpisode creates a new Episode.
func NewEpisode(id, streamID, title string, season shared.SeasonNumber, number shared.EpisodeNumber) *Episode {
	return &Episode{
		ID:        shared.EpisodeID(id),
		StreamID:  streamID,
		Title:     title,
		Season:    season,
		Number:    number,
		Subtitles: nil,
	}
}

// MediaDetail represents full metadata for a media item.
type MediaDetail struct {
	Item      MediaItem
	Seasons   []*Season
	StreamID  string
	Subtitles []Subtitle
}


// NewMediaDetail creates a new MediaDetail.
func NewMediaDetail(item MediaItem, seasons []*Season, streamID string, subtitles []Subtitle) *MediaDetail {
	return &MediaDetail{
		Item:      item,
		Seasons:   seasons,
		StreamID:  streamID,
		Subtitles: subtitles,
	}
}

// Season represents a season with episodes.
type Season struct {
	Number   shared.SeasonNumber
	Name     string
	Episodes []*Episode
}


// NewSeason creates a new Season.
func NewSeason(number shared.SeasonNumber, name string, episodes []*Episode) *Season {
	return &Season{
		Number:   number,
		Name:     name,
		Episodes: episodes,
	}
}

// ProviderRepository defines persistence operations for providers.
type ProviderRepository interface {
	Save(ctx Context, p *Provider) error
	FindByID(ctx Context, id shared.ProviderID) (*Provider, error)
	FindAll(ctx Context) ([]*Provider, error)
	FindEnabled(ctx Context) ([]*Provider, error)
	Delete(ctx Context, id shared.ProviderID) error
}

// Searcher defines the interface for searching a provider's catalog.
type Searcher interface {
	Search(ctx Context, query string) ([]*MediaItem, error)
}

// StreamResolver interface for resolving streams.
type StreamResolver interface {
	Resolve(ctx Context, provider ProviderInterface, streamID string) (*StreamResult, error)
}

