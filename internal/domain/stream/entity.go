package stream

import (
	"context"
	"errors"
	"strings"

	"anthology-dav/internal/domain/provider"
	"anthology-dav/internal/domain/shared"
)

// StreamSource represents a resolved video stream candidate.
type StreamSource struct {
	name      string
	title     string
	url       shared.StreamURL
	quality   shared.Quality
	format    shared.StreamFormat
	isHLS     bool
	audioType shared.AudioType
	audioLang string
	headers   map[string]string
	subtitles []shared.Subtitle
}

// NewStreamSource creates a new StreamSource.
func NewStreamSource(name, title string, url shared.StreamURL, quality shared.Quality, format shared.StreamFormat) (*StreamSource, error) {
	if name == "" {
		return nil, errors.New("stream source name is required")
	}
	if url.IsZero() {
		return nil, errors.New("stream URL is required")
	}
	return &StreamSource{
		name:      name,
		title:     strings.TrimSpace(title),
		url:       url,
		quality:   quality,
		format:    format,
		isHLS:     format == shared.StreamFormatHLS,
		headers:   make(map[string]string),
		subtitles: nil,
	}, nil
}

func (s *StreamSource) Name() string             { return s.name }
func (s *StreamSource) Title() string            { return s.title }
func (s *StreamSource) URL() shared.StreamURL    { return s.url }
func (s *StreamSource) Quality() shared.Quality  { return s.quality }
func (s *StreamSource) Format() shared.StreamFormat { return s.format }
func (s *StreamSource) IsHLS() bool              { return s.isHLS }
func (s *StreamSource) AudioType() shared.AudioType { return s.audioType }
func (s *StreamSource) AudioLang() string        { return s.audioLang }
func (s *StreamSource) Headers() map[string]string { return s.headers }
func (s *StreamSource) Subtitles() []shared.Subtitle { return s.subtitles }

// SetAudioType sets the audio type.
func (s *StreamSource) SetAudioType(at shared.AudioType) {
	s.audioType = at
}

// SetAudioLang sets the audio language.
func (s *StreamSource) SetAudioLang(lang string) {
	s.audioLang = lang
}

// AddHeader adds a header for the stream request.
func (s *StreamSource) AddHeader(key, value string) {
	s.headers[key] = value
}

// SetSubtitles sets the subtitles.
func (s *StreamSource) SetSubtitles(subs []shared.Subtitle) {
	s.subtitles = subs
}

// StreamResult holds the best selected stream along with alternates and subtitles.
type StreamResult struct {
	primary    *StreamSource
	alternates []*StreamSource
	subtitles  []shared.Subtitle
}

func (r *StreamResult) Primary() *StreamSource      { return r.primary }
func (r *StreamResult) Alternates() []*StreamSource { return r.alternates }
func (r *StreamResult) Subtitles() []shared.Subtitle { return r.subtitles }

// NewStreamResult creates a new StreamResult.
func NewStreamResult(primary *StreamSource, alternates []*StreamSource, subtitles []shared.Subtitle) (*StreamResult, error) {
	if primary == nil {
		return nil, errors.New("primary stream source is required")
	}
	return &StreamResult{
		primary:    primary,
		alternates: alternates,
		subtitles:  subtitles,
	}, nil
}

// StreamResolver defines the interface for resolving streams from providers.
type StreamResolver interface {
	Resolve(ctx context.Context, mediaType shared.MediaType, tmdbID int, title, origTitle, year string, season, episode int, providerID shared.ProviderID, audioPref, qualityPref string) (*provider.StreamResult, error)
	DiscoverSources(ctx context.Context, mediaType shared.MediaType, tmdbID int, title, origTitle, year string, season, episode int) ([]DiscoveredSource, error)
}

// StreamProber defines the interface for probing stream availability.
type StreamProber interface {
	Probe(ctx context.Context, source *provider.StreamSource) bool
}

// DiscoveredSource represents a discovered working stream source.
type DiscoveredSource struct {
	ProviderID         string   `json:"provider_id"`
	ProviderName       string   `json:"provider_name"`
	Quality            string   `json:"quality"`
	AudioType          string   `json:"audio_type"`
	AudioLabel         string   `json:"audio_label"`
	AvailableQualities []string `json:"available_qualities"`
}

//go:generate mockgen -source=entity.go -destination=mocks/mock_stream.go -package=mocks