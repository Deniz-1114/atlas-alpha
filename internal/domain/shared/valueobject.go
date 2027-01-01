package shared

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// MediaType represents the type of media content.
type MediaType string

const (
	MediaTypeMovie  MediaType = "movie"
	MediaTypeSeries MediaType = "series"
	MediaTypeAnime  MediaType = "anime"
	MediaTypeLive   MediaType = "live"
)

// AudioType represents the audio track type.
type AudioType string

func (at AudioType) String() string {
	return string(at)
}

const (
	AudioTypeUnknown  AudioType = ""
	AudioTypeSub      AudioType = "sub"      // Original audio + subtitles
	AudioTypeDub      AudioType = "dub"      // Dubbed audio
	AudioTypeOriginal AudioType = "original" // Original audio
	AudioTypeEnDub    AudioType = "en_dub"   // English dub
)

// Quality represents video quality.
type Quality string

func (q Quality) String() string {
	return string(q)
}

const (
	QualityAuto    Quality = "auto"
	Quality2160p   Quality = "2160p"
	Quality1440p   Quality = "1440p"
	Quality1080p   Quality = "1080p"
	Quality720p    Quality = "720p"
	Quality480p    Quality = "480p"
	Quality360p    Quality = "360p"
	Quality240p    Quality = "240p"
)

// StreamFormat represents the stream format.
type StreamFormat string

func (sf StreamFormat) String() string {
	return string(sf)
}

const (
	StreamFormatHLS  StreamFormat = "hls"
	StreamFormatMP4  StreamFormat = "mp4"
	StreamFormatMKV  StreamFormat = "mkv"
	StreamFormatTS   StreamFormat = "ts"
)

// StreamURL represents a validated stream URL.
type StreamURL string

// ParseStreamURL validates and creates a StreamURL.
func ParseStreamURL(s string) (StreamURL, error) {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil {
		return "", fmt.Errorf("parse stream url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("stream url must use http or https")
	}
	if u.Host == "" {
		return "", errors.New("stream url must have a host")
	}
	return StreamURL(u.String()), nil
}

func (u StreamURL) String() string {
	return string(u)
}

func (u StreamURL) URL() *url.URL {
	parsed, _ := url.Parse(string(u))
	return parsed
}

// ProviderID uniquely identifies a provider.
type ProviderID string

func (id ProviderID) String() string {
	return string(id)
}

// IsEmpty reports whether the ProviderID is empty.
func (id ProviderID) IsEmpty() bool {
	return string(id) == ""
}

// MediaID uniquely identifies a media item.
type MediaID string

func (id MediaID) String() string {
	return string(id)
}

// EpisodeID uniquely identifies an episode.
type EpisodeID string

func (id EpisodeID) String() string {
	return string(id)
}

// SeasonNumber represents a season number.
type SeasonNumber int

func (s SeasonNumber) Int() int {
	return int(s)
}

func (s SeasonNumber) String() string {
	return fmt.Sprintf("%02d", int(s))
}

// EpisodeNumber represents an episode number.
type EpisodeNumber int

func (e EpisodeNumber) Int() int {
	return int(e)
}

func (e EpisodeNumber) String() string {
	return fmt.Sprintf("%02d", int(e))
}

// Context is an alias for context.Context for domain layer use.
type Context = context.Context

// Subtitle represents a subtitle track.
type Subtitle struct {
	id       string
	language string
	label    string
	format   string
	url      string
	headers  map[string]string
}

func (s Subtitle) ID() string       { return s.id }
func (s Subtitle) Language() string { return s.language }
func (s Subtitle) Label() string    { return s.label }
func (s Subtitle) Format() string   { return s.format }
func (s Subtitle) URL() string      { return s.url }
func (s Subtitle) Headers() map[string]string { return s.headers }

// NewSubtitle creates a new Subtitle.
func NewSubtitle(id, language, label, format, url string, headers map[string]string) Subtitle {
	return Subtitle{
		id:       id,
		language: language,
		label:    label,
		format:   format,
		url:      url,
		headers:  headers,
	}
}

// IsZero reports whether the StreamURL is empty.
func (u StreamURL) IsZero() bool {
	return string(u) == ""
}