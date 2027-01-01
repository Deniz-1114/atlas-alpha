package media

import (
	"anthology-dav/internal/domain/media"
	"anthology-dav/internal/domain/provider"
	"anthology-dav/internal/domain/stream"
)

// MediaRepository defines persistence operations for media items.
type MediaRepository = media.MediaRepository

// Searcher defines the interface for searching media across providers.
type Searcher = provider.Searcher

// StreamResolver defines the interface for resolving streams.
type StreamResolver = stream.StreamResolver

// StreamProber defines the interface for probing stream availability.
type StreamProber = stream.StreamProber