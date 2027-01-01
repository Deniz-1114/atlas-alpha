package library

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"anthology-dav/internal/domain/shared"
)

// WatchlistItem represents a saved search query.
type WatchlistItem struct {
	id          string
	query       string
	providerID  shared.ProviderID
	createdAt   time.Time
}

// NewWatchlistItem creates a new WatchlistItem.
func NewWatchlistItem(query string, providerID shared.ProviderID) (*WatchlistItem, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("query is required")
	}
	now := time.Now()
	return &WatchlistItem{
		id:         fmt.Sprintf("wl-%d", now.UnixNano()),
		query:      query,
		providerID: providerID,
		createdAt:  now,
	}, nil
}

func (w *WatchlistItem) ID() string              { return w.id }
func (w *WatchlistItem) Query() string           { return w.query }
func (w *WatchlistItem) ProviderID() shared.ProviderID { return w.providerID }
func (w *WatchlistItem) CreatedAt() time.Time    { return w.createdAt }

// LibraryItem represents an item in the user's library.
type LibraryItem struct {
	id               shared.MediaID
	tmdbID           int
	title            string
	originalTitle    string
	year             string
	mediaType        shared.MediaType
	posterURL        string
	backdropURL      string
	overview         string
	selectedProvider shared.ProviderID
	workingProviders []shared.ProviderID
	seasons          []*LibrarySeason
	addedAt          time.Time
}

// LibrarySeason represents a season in the library.
type LibrarySeason struct {
	seasonNumber int
	episodeCount int
}

func NewLibrarySeason(seasonNumber, episodeCount int) *LibrarySeason {
	return &LibrarySeason{
		seasonNumber: seasonNumber,
		episodeCount: episodeCount,
	}
}

func (s *LibrarySeason) SeasonNumber() int { return s.seasonNumber }
func (s *LibrarySeason) EpisodeCount() int { return s.episodeCount }

// NewLibraryItem creates a new LibraryItem.
func NewLibraryItem(tmdbID int, title, originalTitle, year string, mediaType shared.MediaType, posterURL, backdropURL, overview string) (*LibraryItem, error) {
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
	return &LibraryItem{
		id:            shared.MediaID(fmt.Sprintf("%s:%d", mediaType, tmdbID)),
		tmdbID:        tmdbID,
		title:         title,
		originalTitle: strings.TrimSpace(originalTitle),
		year:          strings.TrimSpace(year),
		mediaType:     mediaType,
		posterURL:     strings.TrimSpace(posterURL),
		backdropURL:   strings.TrimSpace(backdropURL),
		overview:      strings.TrimSpace(overview),
		addedAt:       now,
	}, nil
}

func (l *LibraryItem) ID() shared.MediaID                  { return l.id }
func (l *LibraryItem) TMDBID() int                         { return l.tmdbID }
func (l *LibraryItem) Title() string                       { return l.title }
func (l *LibraryItem) OriginalTitle() string               { return l.originalTitle }
func (l *LibraryItem) Year() string                        { return l.year }
func (l *LibraryItem) MediaType() shared.MediaType         { return l.mediaType }
func (l *LibraryItem) PosterURL() string                   { return l.posterURL }
func (l *LibraryItem) BackdropURL() string                 { return l.backdropURL }
func (l *LibraryItem) Overview() string                    { return l.overview }
func (l *LibraryItem) SelectedProvider() shared.ProviderID { return l.selectedProvider }
func (l *LibraryItem) WorkingProviders() []shared.ProviderID { return l.workingProviders }
func (l *LibraryItem) Seasons() []*LibrarySeason           { return l.seasons }
func (l *LibraryItem) AddedAt() time.Time                  { return l.addedAt }

// SetSelectedProvider sets the preferred provider.
func (l *LibraryItem) SetSelectedProvider(providerID shared.ProviderID) {
	l.selectedProvider = providerID
}

// AddWorkingProvider adds a verified working provider.
func (l *LibraryItem) AddWorkingProvider(providerID shared.ProviderID) {
	for _, p := range l.workingProviders {
		if p == providerID {
			return
		}
	}
	l.workingProviders = append(l.workingProviders, providerID)
}

// SetSeasons sets the seasons.
func (l *LibraryItem) SetSeasons(seasons []*LibrarySeason) {
	l.seasons = seasons
}

// IsMovie checks if this is a movie.
func (l *LibraryItem) IsMovie() bool {
	return l.mediaType == shared.MediaTypeMovie
}

// IsSeries checks if this is a series.
func (l *LibraryItem) IsSeries() bool {
	return l.mediaType == shared.MediaTypeSeries || l.mediaType == shared.MediaTypeAnime
}

// WatchlistRepository defines persistence for watchlist items.
type WatchlistRepository interface {
	Save(ctx shared.Context, item *WatchlistItem) error
	FindAll(ctx shared.Context) ([]*WatchlistItem, error)
	FindByProvider(ctx shared.Context, providerID shared.ProviderID) ([]*WatchlistItem, error)
	Delete(ctx shared.Context, id string) error
}

// LibraryRepository defines persistence for library items.
type LibraryRepository interface {
	Save(ctx shared.Context, item *LibraryItem) error
	FindByID(ctx shared.Context, id shared.MediaID) (*LibraryItem, error)
	FindByTMDBID(ctx shared.Context, mediaType shared.MediaType, tmdbID int) (*LibraryItem, error)
	FindAll(ctx shared.Context) ([]*LibraryItem, error)
	FindByType(ctx shared.Context, mediaType shared.MediaType) ([]*LibraryItem, error)
	Delete(ctx shared.Context, id shared.MediaID) error
}

//go:generate mockgen -source=entity.go -destination=mocks/mock_library.go -package=mocks