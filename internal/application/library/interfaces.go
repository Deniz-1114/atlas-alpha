package library

import (
	"anthology-dav/internal/domain/library"
)

// LibraryRepository defines persistence operations for library items.
type LibraryRepository = library.LibraryRepository

// WatchlistRepository defines persistence operations for watchlist items.
type WatchlistRepository = library.WatchlistRepository