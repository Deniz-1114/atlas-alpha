package live

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"anthology-dav/internal/domain/shared"
)

// Channel represents a live TV channel.
type Channel struct {
	id          string
	name        string
	group       string
	logo        string
	tvgID       string
	tvgName     string
	tvgLogo     string
	tvgShift    string
	tvgChno     string
	tvcGuide    string
	categories  []string
	enabled     bool
	sources     []*ChannelSource
	createdAt   time.Time
	updatedAt   time.Time
}

// ChannelSource represents a stream source for a live channel.
type ChannelSource struct {
	id          string
	name        string
	url         shared.StreamURL
	quality     shared.Quality
	priority    int
	enabled     bool
	headers     map[string]string
	requiresAuth bool
}

// NewChannel creates a new Channel.
func NewChannel(name, group, logo string) (*Channel, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("channel name is required")
	}
	now := time.Now()
	return &Channel{
		id:         strings.ToLower(strings.ReplaceAll(name, " ", "-")),
		name:       name,
		group:      strings.TrimSpace(group),
		logo:       strings.TrimSpace(logo),
		categories: nil,
		enabled:    true,
		sources:    nil,
		createdAt:  now,
		updatedAt:  now,
	}, nil
}

// Reconstitute rebuilds a Channel from persistence.
func Reconstitute(
	id, name, group, logo, tvgID, tvgName, tvgLogo, tvgShift, tvgChno, tvcGuide string,
	categories []string,
	enabled bool,
	sources []*ChannelSource,
	createdAt, updatedAt time.Time,
) *Channel {
	return &Channel{
		id:         id,
		name:       name,
		group:      group,
		logo:       logo,
		tvgID:      tvgID,
		tvgName:    tvgName,
		tvgLogo:    tvgLogo,
		tvgShift:   tvgShift,
		tvgChno:    tvgChno,
		tvcGuide:   tvcGuide,
		categories: categories,
		enabled:    enabled,
		sources:    sources,
		createdAt:  createdAt,
		updatedAt:  updatedAt,
	}
}

func (c *Channel) ID() string              { return c.id }
func (c *Channel) Name() string            { return c.name }
func (c *Channel) Group() string           { return c.group }
func (c *Channel) Logo() string            { return c.logo }
func (c *Channel) TVGID() string           { return c.tvgID }
func (c *Channel) TVGName() string         { return c.tvgName }
func (c *Channel) TVGLogo() string         { return c.tvgLogo }
func (c *Channel) TVGShift() string        { return c.tvgShift }
func (c *Channel) TVGChno() string         { return c.tvgChno }
func (c *Channel) TVCGuide() string        { return c.tvcGuide }
func (c *Channel) Categories() []string    { return c.categories }
func (c *Channel) Enabled() bool           { return c.enabled }
func (c *Channel) Sources() []*ChannelSource { return c.sources }
func (c *Channel) CreatedAt() time.Time    { return c.createdAt }
func (c *Channel) UpdatedAt() time.Time    { return c.updatedAt }

// SetEnabled enables or disables the channel.
func (c *Channel) SetEnabled(enabled bool) {
	c.enabled = enabled
	c.updatedAt = time.Now()
}

// AddSource adds a stream source to the channel.
func (c *Channel) AddSource(source *ChannelSource) {
	c.sources = append(c.sources, source)
	c.updatedAt = time.Now()
}

// SetCategories sets the channel categories.
func (c *Channel) SetCategories(categories []string) {
	c.categories = categories
	c.updatedAt = time.Now()
}

// SetEPGInfo sets the EPG information.
func (c *Channel) SetEPGInfo(tvgID, tvgName, tvgLogo, tvgShift, tvgChno, tvcGuide string) {
	c.tvgID = tvgID
	c.tvgName = tvgName
	c.tvgLogo = tvgLogo
	c.tvgShift = tvgShift
	c.tvgChno = tvgChno
	c.tvcGuide = tvcGuide
	c.updatedAt = time.Now()
}

// NewChannelSource creates a new ChannelSource.
func NewChannelSource(name string, url shared.StreamURL, quality shared.Quality, priority int) *ChannelSource {
	return &ChannelSource{
		id:           fmt.Sprintf("%s-%s", name, quality),
		name:         name,
		url:          url,
		quality:      quality,
		priority:     priority,
		enabled:      true,
		headers:      make(map[string]string),
		requiresAuth: false,
	}
}

func (s *ChannelSource) ID() string              { return s.id }
func (s *ChannelSource) Name() string            { return s.name }
func (s *ChannelSource) URL() shared.StreamURL   { return s.url }
func (s *ChannelSource) Quality() shared.Quality { return s.quality }
func (s *ChannelSource) Priority() int           { return s.priority }
func (s *ChannelSource) Enabled() bool           { return s.enabled }
func (s *ChannelSource) Headers() map[string]string { return s.headers }
func (s *ChannelSource) RequiresAuth() bool      { return s.requiresAuth }

// SetEnabled enables or disables the source.
func (s *ChannelSource) SetEnabled(enabled bool) {
	s.enabled = enabled
}

// AddHeader adds a header.
func (s *ChannelSource) AddHeader(key, value string) {
	s.headers[key] = value
}

// SetRequiresAuth sets whether the source requires authentication.
func (s *ChannelSource) SetRequiresAuth(requires bool) {
	s.requiresAuth = requires
}

// ChannelRepository defines persistence operations for live channels.
type ChannelRepository interface {
	Save(ctx shared.Context, ch *Channel) error
	FindByID(ctx shared.Context, id string) (*Channel, error)
	FindAll(ctx shared.Context) ([]*Channel, error)
	FindEnabled(ctx shared.Context) ([]*Channel, error)
	FindByGroup(ctx shared.Context, group string) ([]*Channel, error)
	Delete(ctx shared.Context, id string) error
}

// M3USourceRepository defines persistence operations for M3U sources.
type M3USourceRepository interface {
	Save(ctx shared.Context, src *M3USource) error
	FindAll(ctx shared.Context) ([]*M3USource, error)
	Delete(ctx shared.Context, id string) error
}

// EPGSourceRepository defines persistence operations for EPG sources.
type EPGSourceRepository interface {
	Save(ctx shared.Context, src *EPGSource) error
	FindAll(ctx shared.Context) ([]*EPGSource, error)
	Delete(ctx shared.Context, id string) error
}

// M3USource represents an M3U playlist source.
type M3USource struct {
	id          string
	url           string
	name          string
	categories    []string
	enabled       bool
	lastFetched   time.Time
	lastParsed    time.Time
	channelCount  int
	errorCount    int
	lastError     string
}

func (m *M3USource) ID() string          { return m.id }
func (m *M3USource) URL() string         { return m.url }
func (m *M3USource) Name() string        { return m.name }
func (m *M3USource) Categories() []string { return m.categories }
func (m *M3USource) Enabled() bool       { return m.enabled }
func (m *M3USource) LastFetched() time.Time { return m.lastFetched }
func (m *M3USource) LastParsed() time.Time { return m.lastParsed }
func (m *M3USource) ChannelCount() int   { return m.channelCount }
func (m *M3USource) ErrorCount() int     { return m.errorCount }
func (m *M3USource) LastError() string   { return m.lastError }

// NewM3USource creates a new M3U source.
func NewM3USource(url, name string, categories []string) (*M3USource, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, errors.New("M3U URL is required")
	}
	return &M3USource{
		id:         "m3u-" + strings.ReplaceAll(strings.ToLower(name), " ", "-"),
		url:        url,
		name:       strings.TrimSpace(name),
		categories: categories,
		enabled:    true,
	}, nil
}

// EPGSource represents an XMLTV EPG source.
type EPGSource struct {
	id          string
	url         string
	name        string
	enabled     bool
	lastFetched time.Time
	programCount int
	errorCount   int
	lastError    string
}

func (e *EPGSource) ID() string         { return e.id }
func (e *EPGSource) URL() string        { return e.url }
func (e *EPGSource) Name() string       { return e.name }
func (e *EPGSource) Enabled() bool      { return e.enabled }
func (e *EPGSource) LastFetched() time.Time { return e.lastFetched }
func (e *EPGSource) ProgramCount() int  { return e.programCount }
func (e *EPGSource) ErrorCount() int    { return e.errorCount }
func (e *EPGSource) LastError() string  { return e.lastError }

// NewEPGSource creates a new EPG source.
func NewEPGSource(url, name string) (*EPGSource, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, errors.New("EPG URL is required")
	}
	return &EPGSource{
		id:      "epg-" + strings.ReplaceAll(strings.ToLower(name), " ", "-"),
		url:     url,
		name:    strings.TrimSpace(name),
		enabled: true,
	}, nil
}

//go:generate mockgen -source=entity.go -destination=mocks/mock_live.go -package=mocks