package live

import (
	"anthology-dav/internal/domain/live"
)

// ChannelRepository defines persistence operations for live channels.
type ChannelRepository = live.ChannelRepository

// M3USourceRepository defines persistence operations for M3U sources.
type M3USourceRepository = live.M3USourceRepository

// EPGSourceRepository defines persistence operations for EPG sources.
type EPGSourceRepository = live.EPGSourceRepository