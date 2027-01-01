package provider

import (
	"anthology-dav/internal/domain/provider"
)

// ProviderRepository defines persistence operations for providers.
type ProviderRepository = provider.ProviderRepository

// ProviderInterface defines the standard interface for all providers.
type ProviderInterface = provider.ProviderInterface

// Searcher defines the interface for searching a provider's catalog.
type Searcher = provider.Searcher