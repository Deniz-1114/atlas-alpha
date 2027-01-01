package application

import (
	"go.uber.org/zap"

	"anthology-dav/internal/application/core"
	appLibrary "anthology-dav/internal/application/library"
	appLive "anthology-dav/internal/application/live"
	appMedia "anthology-dav/internal/application/media"
	appProvider "anthology-dav/internal/application/provider"
	appStream "anthology-dav/internal/application/stream"
	"anthology-dav/internal/domain/provider"
	"anthology-dav/internal/domain/stream"
)

// Commands aggregates all command handlers.
type Commands struct {
	// Media/Library
	AddToLibrary       core.CommandHandler[appMedia.AddToLibraryCommand, string]
	RemoveFromLibrary  core.CommandHandler[appMedia.RemoveFromLibraryCommand, struct{}]
	SetPreferredProvider core.CommandHandler[appMedia.SetPreferredProviderCommand, struct{}]

	// Provider
	RegisterProvider core.CommandHandler[appProvider.RegisterProviderCommand, string]
	UpdateProvider   core.CommandHandler[appProvider.UpdateProviderCommand, struct{}]
	DeleteProvider   core.CommandHandler[appProvider.DeleteProviderCommand, struct{}]

	// Live
	AddChannel         core.CommandHandler[appLive.AddChannelCommand, string]
	UpdateChannel      core.CommandHandler[appLive.UpdateChannelCommand, struct{}]
	DeleteChannel      core.CommandHandler[appLive.DeleteChannelCommand, struct{}]
	AddChannelSource   core.CommandHandler[appLive.AddChannelSourceCommand, string]
	AddM3USource       core.CommandHandler[appLive.AddM3USourceCommand, string]
	AddEPGSource       core.CommandHandler[appLive.AddEPGSourceCommand, string]

	// Library
	AddToUserLibrary      core.CommandHandler[appLibrary.AddToLibraryCommand, string]
	RemoveFromUserLibrary core.CommandHandler[appLibrary.RemoveFromLibraryCommand, struct{}]
	SetUserPreferredProvider core.CommandHandler[appLibrary.SetPreferredProviderCommand, struct{}]
	AddWatchlist          core.CommandHandler[appLibrary.AddWatchlistCommand, string]
	RemoveWatchlist       core.CommandHandler[appLibrary.RemoveWatchlistCommand, struct{}]
}

// Queries aggregates all query handlers.
type Queries struct {
	// Media/Library
	GetMedia          core.QueryHandler[appMedia.GetMediaQuery, appMedia.MediaDTO]
	ListMedia         core.QueryHandler[appMedia.ListMediaQuery, appMedia.SearchResult]
	SearchMedia       core.QueryHandler[appMedia.SearchMediaQuery, appMedia.SearchResult]
	GetMediaSources   core.QueryHandler[appMedia.GetMediaSourcesQuery, []appProvider.ProviderStreamSource]

	// Provider
	GetProvider          core.QueryHandler[appProvider.GetProviderQuery, appProvider.ProviderDTO]
	ListProviders        core.QueryHandler[appProvider.ListProvidersQuery, []appProvider.ProviderDTO]
	GetProviderCatalog   core.QueryHandler[appProvider.GetProviderCatalogQuery, appProvider.CatalogResult]
	SearchProvider       core.QueryHandler[appProvider.SearchProviderQuery, appProvider.CatalogResult]
	GetProviderDetails   core.QueryHandler[appProvider.GetProviderDetailsQuery, *appProvider.MediaDetail]
	GetProviderEpisodes  core.QueryHandler[appProvider.GetProviderEpisodesQuery, []*appProvider.ProviderEpisodeDTO]
	ResolveProviderStream core.QueryHandler[appProvider.ResolveProviderStreamQuery, *appProvider.ProviderStreamResultDTO]

	// Stream
	ResolveStream      core.QueryHandler[appStream.ResolveStreamQuery, appStream.StreamResultDTO]
	DiscoverSources    core.QueryHandler[appStream.DiscoverSourcesQuery, []appStream.DiscoveredSourceDTO]
	ProbeStream        core.QueryHandler[appStream.ProbeStreamQuery, bool]

	// Live
	GetChannel         core.QueryHandler[appLive.GetChannelQuery, appLive.ChannelDTO]
	ListChannels       core.QueryHandler[appLive.ListChannelsQuery, []appLive.ChannelDTO]
	GetChannelSources  core.QueryHandler[appLive.GetChannelSourcesQuery, []appLive.ChannelSourceDTO]
	GetM3USources      core.QueryHandler[appLive.GetM3USourcesQuery, []appLive.M3USourceDTO]
	GetEPGSources      core.QueryHandler[appLive.GetEPGSourcesQuery, []appLive.EPGSourceDTO]

	// Library
	GetLibraryItem     core.QueryHandler[appLibrary.GetLibraryItemQuery, appLibrary.LibraryItemDTO]
	ListLibrary        core.QueryHandler[appLibrary.ListLibraryQuery, []appLibrary.LibraryItemDTO]
	GetWatchlist       core.QueryHandler[appLibrary.GetWatchlistQuery, []appLibrary.WatchlistItemDTO]
}

// Application is the entry point for all use cases.
type Application struct {
	Commands Commands
	Queries  Queries
}

// NewApplication wires all use cases with decorators.
func NewApplication(
	mediaRepo appMedia.MediaRepository,
	providerRepo appProvider.ProviderRepository,
	liveRepo appLive.ChannelRepository,
	libraryRepo appLibrary.LibraryRepository,
	watchlistRepo appLibrary.WatchlistRepository,
	providers map[string]provider.ProviderInterface,
	streamResolver stream.StreamResolver,
	streamProber stream.StreamProber,
	logger *zap.Logger,
) *Application {
	// Media/Library commands
	addToLibrary := core.ApplyCommandDecorators(
		appMedia.NewAddToLibraryHandler(mediaRepo, nil), // EventPublisher nil for now
		logger,
	)
	removeFromLibrary := core.ApplyCommandDecorators(
		appMedia.NewRemoveFromLibraryHandler(mediaRepo),
		logger,
	)
	setPreferredProvider := core.ApplyCommandDecorators(
		appMedia.NewSetPreferredProviderHandler(mediaRepo),
		logger,
	)

	// Provider commands
	registerProvider := core.ApplyCommandDecorators(
		appProvider.NewRegisterProviderHandler(providerRepo, nil),
		logger,
	)
	updateProvider := core.ApplyCommandDecorators(
		appProvider.NewUpdateProviderHandler(providerRepo),
		logger,
	)
	deleteProvider := core.ApplyCommandDecorators(
		appProvider.NewDeleteProviderHandler(providerRepo),
		logger,
	)

	// Live commands
	addChannel := core.ApplyCommandDecorators(
		appLive.NewAddChannelHandler(liveRepo, nil),
		logger,
	)
	updateChannel := core.ApplyCommandDecorators(
		appLive.NewUpdateChannelHandler(liveRepo),
		logger,
	)
	deleteChannel := core.ApplyCommandDecorators(
		appLive.NewDeleteChannelHandler(liveRepo),
		logger,
	)
	addChannelSource := core.ApplyCommandDecorators(
		appLive.NewAddChannelSourceHandler(liveRepo),
		logger,
	)

	// Library commands
	addToUserLibrary := core.ApplyCommandDecorators(
		appLibrary.NewAddToLibraryHandler(libraryRepo, nil),
		logger,
	)
	removeFromUserLibrary := core.ApplyCommandDecorators(
		appLibrary.NewRemoveFromLibraryHandler(libraryRepo),
		logger,
	)
	setUserPreferredProvider := core.ApplyCommandDecorators(
		appLibrary.NewSetPreferredProviderHandler(libraryRepo),
		logger,
	)
	addWatchlist := core.ApplyCommandDecorators(
		appLibrary.NewAddWatchlistHandler(watchlistRepo, nil),
		logger,
	)
	removeWatchlist := core.ApplyCommandDecorators(
		appLibrary.NewRemoveWatchlistHandler(watchlistRepo),
		logger,
	)

	// Media queries
	getMedia := core.ApplyQueryDecorators(
		appMedia.NewGetMediaHandler(mediaRepo),
		logger,
	)
	listMedia := core.ApplyQueryDecorators(
		appMedia.NewListMediaHandler(mediaRepo),
		logger,
	)
	searchMedia := core.ApplyQueryDecorators(
		appMedia.NewSearchMediaHandler(mapToSearchers(providers)),
		logger,
	)
	getMediaSources := core.ApplyQueryDecorators(
		appMedia.NewGetMediaSourcesHandler(streamResolver, streamProber),
		logger,
	)

	// Provider queries
	getProvider := core.ApplyQueryDecorators(
		appProvider.NewGetProviderHandler(providerRepo),
		logger,
	)
	listProviders := core.ApplyQueryDecorators(
		appProvider.NewListProvidersHandler(providerRepo),
		logger,
	)
	getProviderCatalog := core.ApplyQueryDecorators(
		appProvider.NewGetProviderCatalogHandler(providers),
		logger,
	)
	searchProvider := core.ApplyQueryDecorators(
		appProvider.NewSearchProviderHandler(providers),
		logger,
	)
	getProviderDetails := core.ApplyQueryDecorators(
		appProvider.NewGetProviderDetailsHandler(providers),
		logger,
	)
	getProviderEpisodes := core.ApplyQueryDecorators(
		appProvider.NewGetProviderEpisodesHandler(providers),
		logger,
	)
	resolveProviderStream := core.ApplyQueryDecorators(
		appProvider.NewResolveProviderStreamHandler(providers),
		logger,
	)

	// Stream queries
	resolveStream := core.ApplyQueryDecorators(
		appStream.NewResolveStreamHandler(streamResolver, streamProber),
		logger,
	)
	discoverSources := core.ApplyQueryDecorators(
		appStream.NewDiscoverSourcesHandler(streamResolver),
		logger,
	)
	probeStream := core.ApplyQueryDecorators(
		appStream.NewProbeStreamHandler(streamProber),
		logger,
	)

	// Live queries
	getChannel := core.ApplyQueryDecorators(
		appLive.NewGetChannelHandler(liveRepo),
		logger,
	)
	listChannels := core.ApplyQueryDecorators(
		appLive.NewListChannelsHandler(liveRepo),
		logger,
	)
	getChannelSources := core.ApplyQueryDecorators(
		appLive.NewGetChannelSourcesHandler(liveRepo),
		logger,
	)

	// Library queries
	getLibraryItem := core.ApplyQueryDecorators(
		appLibrary.NewGetLibraryItemHandler(libraryRepo),
		logger,
	)
	listLibrary := core.ApplyQueryDecorators(
		appLibrary.NewListLibraryHandler(libraryRepo),
		logger,
	)
	getWatchlist := core.ApplyQueryDecorators(
		appLibrary.NewGetWatchlistHandler(watchlistRepo),
		logger,
	)

	return &Application{
		Commands: Commands{
			AddToLibrary:           addToLibrary,
			RemoveFromLibrary:      removeFromLibrary,
			SetPreferredProvider:   setPreferredProvider,
			RegisterProvider:       registerProvider,
			UpdateProvider:         updateProvider,
			DeleteProvider:         deleteProvider,
			AddChannel:             addChannel,
			UpdateChannel:          updateChannel,
			DeleteChannel:          deleteChannel,
			AddChannelSource:       addChannelSource,
			AddM3USource:           appLive.NewAddM3USourceHandler(),
			AddEPGSource:           appLive.NewAddEPGSourceHandler(),
			AddToUserLibrary:       addToUserLibrary,
			RemoveFromUserLibrary:  removeFromUserLibrary,
			SetUserPreferredProvider: setUserPreferredProvider,
			AddWatchlist:           addWatchlist,
			RemoveWatchlist:        removeWatchlist,
		},
		Queries: Queries{
			GetMedia:             getMedia,
			ListMedia:            listMedia,
			SearchMedia:          searchMedia,
			GetMediaSources:      getMediaSources,
			GetProvider:          getProvider,
			ListProviders:        listProviders,
			GetProviderCatalog:   getProviderCatalog,
			SearchProvider:       searchProvider,
			GetProviderDetails:   getProviderDetails,
			GetProviderEpisodes:  getProviderEpisodes,
			ResolveProviderStream: resolveProviderStream,
			ResolveStream:        resolveStream,
			DiscoverSources:      discoverSources,
			ProbeStream:          probeStream,
			GetChannel:           getChannel,
			ListChannels:         listChannels,
			GetChannelSources:    getChannelSources,
			GetM3USources:        appLive.NewGetM3USourcesHandler(),
			GetEPGSources:        appLive.NewGetEPGSourcesHandler(),
			GetLibraryItem:       getLibraryItem,
			ListLibrary:          listLibrary,
			GetWatchlist:         getWatchlist,
		},
	}
}

func mapToSearchers(providers map[string]provider.ProviderInterface) map[string]provider.Searcher {
	searchers := make(map[string]provider.Searcher)
	for k, v := range providers {
		if s, ok := v.(provider.Searcher); ok {
			searchers[k] = s
		}
	}
	return searchers
}