package stream

import (
	"anthology-dav/internal/domain/stream"
)

// StreamResolver defines the interface for resolving streams.
type StreamResolver = stream.StreamResolver

// StreamProber defines the interface for probing stream availability.
type StreamProber = stream.StreamProber

// DiscoveredSource represents a discovered working stream source.
type DiscoveredSource = stream.DiscoveredSource