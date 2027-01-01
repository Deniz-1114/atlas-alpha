package stream

import (
	"context"
	"fmt"

	"anthology-dav/internal/application/core"
	"anthology-dav/internal/domain/provider"
	"anthology-dav/internal/domain/shared"
)

// ResolveStreamQuery resolves a stream for a media item.
type ResolveStreamQuery struct {
	MediaType    shared.MediaType
	TMDBID       int
	Title        string
	OriginalTitle string
	Year         string
	Season       int
	Episode      int
	ProviderID   shared.ProviderID
	AudioPref    string
	QualityPref  string
}

// ResolveStreamHandler handles ResolveStreamQuery.
type ResolveStreamHandler struct {
	resolver StreamResolver
	prober   StreamProber
}

func NewResolveStreamHandler(resolver StreamResolver, prober StreamProber) *ResolveStreamHandler {
	return &ResolveStreamHandler{resolver: resolver, prober: prober}
}

func (h *ResolveStreamHandler) Handle(ctx context.Context, q ResolveStreamQuery) (StreamResultDTO, error) {
	// This would use the multi-resolver to discover and resolve streams
	// For now, return empty - implementation depends on stream resolver integration
	return StreamResultDTO{}, fmt.Errorf("not implemented")
}

// DiscoverSourcesQuery discovers available stream sources.
type DiscoverSourcesQuery struct {
	MediaType     shared.MediaType
	TMDBID        int
	Title         string
	OriginalTitle string
	Year          string
	Season        int
	Episode       int
}

// DiscoverSourcesHandler handles DiscoverSourcesQuery.
type DiscoverSourcesHandler struct {
	resolver StreamResolver
}

func NewDiscoverSourcesHandler(resolver StreamResolver) *DiscoverSourcesHandler {
	return &DiscoverSourcesHandler{resolver: resolver}
}

func (h *DiscoverSourcesHandler) Handle(ctx context.Context, q DiscoverSourcesQuery) ([]DiscoveredSourceDTO, error) {
	// This would use the multi-resolver to discover sources
	return nil, fmt.Errorf("not implemented")
}

// ProbeStreamQuery probes a stream source for availability.
type ProbeStreamQuery struct {
	Source *StreamSourceDTO
}

// ProbeStreamHandler handles ProbeStreamQuery.
type ProbeStreamHandler struct {
	prober StreamProber
}

func NewProbeStreamHandler(prober StreamProber) *ProbeStreamHandler {
	return &ProbeStreamHandler{prober: prober}
}

func (h *ProbeStreamHandler) Handle(ctx context.Context, q ProbeStreamQuery) (bool, error) {
	if q.Source == nil {
		return false, fmt.Errorf("probe stream: %w", shared.ErrInvalidInput)
	}

	// Convert DTO to domain
	source := &provider.StreamSource{}
	// Implementation would convert DTO to domain type

	return h.prober.Probe(ctx, source), nil
}

// Compile-time interface checks
var _ core.QueryHandler[ResolveStreamQuery, StreamResultDTO] = (*ResolveStreamHandler)(nil)
var _ core.QueryHandler[DiscoverSourcesQuery, []DiscoveredSourceDTO] = (*DiscoverSourcesHandler)(nil)
var _ core.QueryHandler[ProbeStreamQuery, bool] = (*ProbeStreamHandler)(nil)