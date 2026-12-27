// Package xtream exposes a small Xtream Codes-compatible API over Atlas Server's
// existing live catalog, library, local media, stream resolver, and XMLTV guide.
package xtream

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"anthology-dav/auth"
	"anthology-dav/config"
	"anthology-dav/live"
	"anthology-dav/media"
	"anthology-dav/providers"
	"anthology-dav/stream"
)

const (
	vodLibraryCategoryID   int64 = 1001
	vodLocalCategoryID     int64 = 1002
	seriesLibraryCategoryID int64 = 2001
	seriesEpisodeBase      int64 = 1_000_000
	seriesEpisodePart      int64 = 1_000
)

// Handler serves the common Xtream Codes API routes. Credentials are supplied
// by the operator and are intentionally separate from Atlas admin credentials.
type Handler struct {
	username  string
	password  string
	publicURL string
	resolver  *stream.MultiResolver
	live      http.Handler
	mediaFile http.Handler
	guide     http.Handler
	limiter   *auth.AuthRateLimiter
}

func NewHandler(username, password, publicURL string, resolver *stream.MultiResolver, liveHandler, mediaFileHandler, guideHandler http.Handler) *Handler {
	return &Handler{
		username:  strings.TrimSpace(username),
		password:  strings.TrimSpace(password),
		publicURL: strings.TrimRight(strings.TrimSpace(publicURL), "/"),
		resolver:  resolver,
		live:      liveHandler,
		mediaFile: mediaFileHandler,
		guide:     guideHandler,
		limiter:   auth.NewAuthRateLimiter(10, 10*time.Minute, 15*time.Minute),
	}
}

func (h *Handler) Enabled() bool {
	return h != nil && h.username != "" && h.password != ""
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !h.Enabled() {
		http.Error(w, "Xtream compatibility is disabled; set XTREAM_USERNAME and XTREAM_PASSWORD", http.StatusNotFound)
		return
	}
	if !h.authenticate(w, r) {
		return
	}

	switch {
	case r.URL.Path == "/player_api.php":
		h.handlePlayerAPI(w, r)
	case r.URL.Path == "/get.php":
		h.handlePlaylist(w, r)
	case r.URL.Path == "/xmltv.php":
		h.handleXMLTV(w, r)
	case strings.HasPrefix(r.URL.Path, "/live/"):
		h.handleLiveStream(w, r)
	case strings.HasPrefix(r.URL.Path, "/movie/"):
		h.handleMovieStream(w, r)
	case strings.HasPrefix(r.URL.Path, "/series/"):
		h.handleEpisodeStream(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) authenticate(w http.ResponseWriter, r *http.Request) bool {
	var username, password string
	switch r.URL.Path {
	case "/player_api.php", "/get.php", "/xmltv.php":
		username, password = r.URL.Query().Get("username"), r.URL.Query().Get("password")
		if username == "" && password == "" {
			username, password, _ = r.BasicAuth()
		}
	default:
		parts := strings.Split(strings.Trim(r.URL.EscapedPath(), "/"), "/")
		if len(parts) >= 4 {
			username, _ = url.PathUnescape(parts[1])
			password, _ = url.PathUnescape(parts[2])
		}
	}

	ip := clientIP(r.RemoteAddr)
	if ok, retryAfter := h.limiter.Allow(ip); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		http.Error(w, "too many failed Xtream authentication attempts", http.StatusTooManyRequests)
		return false
	}
	userOK := subtle.ConstantTimeCompare([]byte(username), []byte(h.username)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(password), []byte(h.password)) == 1
	if !userOK || !passOK {
		h.limiter.RecordFailure(ip)
		if r.URL.Path == "/player_api.php" {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]any{"user_info": map[string]any{"auth": 0, "status": "Invalid credentials"}, "server_info": map[string]any{}})
		} else {
			http.Error(w, "invalid Xtream credentials", http.StatusUnauthorized)
		}
		return false
	}
	h.limiter.Reset(ip)
	return true
}

func clientIP(remote string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remote))
	if err == nil {
		return host
	}
	return strings.Trim(strings.TrimSpace(remote), "[]")
}

func (h *Handler) handlePlayerAPI(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	action := strings.TrimSpace(q.Get("action"))
	switch action {
	case "":
		writeJSON(w, map[string]any{"user_info": h.userInfo(), "server_info": h.serverInfo(r)})
	case "get_live_categories":
		writeJSON(w, h.liveCategories(r.Context()))
	case "get_live_streams":
		writeJSON(w, h.liveStreams(r))
	case "get_vod_categories":
		writeJSON(w, h.vodCategories())
	case "get_vod_streams":
		writeJSON(w, h.vodStreams(r))
	case "get_vod_info":
		writeJSON(w, h.vodInfo(r.Context(), q.Get("vod_id")))
	case "get_series_categories":
		writeJSON(w, h.seriesCategories())
	case "get_series":
		writeJSON(w, h.seriesList())
	case "get_series_info":
		writeJSON(w, h.seriesInfo(r, q.Get("series_id")))
	case "get_short_epg":
		writeJSON(w, map[string]any{"epg_listings": []any{}})
	default:
		writeJSON(w, map[string]any{"error": "unsupported action"})
	}
}

func (h *Handler) userInfo() map[string]any {
	return map[string]any{
		"username": h.username, "password": h.password, "message": "Atlas Server Xtream API",
		"auth": 1, "status": "Active", "exp_date": nil, "is_trial": "0",
		"active_cons": "0", "created_at": strconv.FormatInt(time.Now().Unix(), 10),
		"max_connections": "1", "allowed_output_formats": []string{"ts", "m3u8", "mp4"},
	}
}

func (h *Handler) serverInfo(r *http.Request) map[string]any {
	proto := "http"
	host := r.Host
	port := ""
	if publicURL, err := url.Parse(h.origin(r)); err == nil && publicURL.Host != "" {
		if publicURL.Scheme != "" {
			proto = publicURL.Scheme
		}
		host, port = publicURL.Hostname(), publicURL.Port()
	} else {
		if r.TLS != nil || strings.EqualFold(strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0]), "https") {
			proto = "https"
		}
		if parsedHost, parsedPort, err := net.SplitHostPort(r.Host); err == nil {
			host, port = parsedHost, parsedPort
		}
	}
	if port == "" {
		if proto == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	now := time.Now()
	return map[string]any{
		"url": host, "port": port, "https_port": port, "server_protocol": proto,
		"rtmp_port": "0", "timezone": "UTC", "timestamp_now": now.Unix(),
		"time_now": now.UTC().Format("2006-01-02 15:04:05"), "process": true,
	}
}

func (h *Handler) liveCategories(ctx context.Context) []map[string]any {
	groups := make(map[string]bool)
	for _, ch := range live.GetVisibleChannels(ctx) {
		groups[channelGroup(ch)] = true
	}
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sortStrings(names)
	out := make([]map[string]any, 0, len(names))
	for _, name := range names {
		out = append(out, map[string]any{"category_id": stableID("live-category:" + name), "category_name": name, "parent_id": 0})
	}
	return out
}

func (h *Handler) liveStreams(r *http.Request) []map[string]any {
	channels := live.GetVisibleChannels(r.Context())
	out := make([]map[string]any, 0, len(channels))
	base := h.origin(r)
	for _, ch := range channels {
		for _, option := range liveSourceOptions(ch) {
			name := channelName(ch)
			if option.label != "" {
				name += " · " + option.label
			}
			out = append(out, h.liveStreamRow(base, ch, option.id, name, option.label))
		}
	}
	for i := range out {
		out[i]["num"] = i + 1
	}
	return out
}

func (h *Handler) liveStreamRow(base string, ch live.Channel, id int64, name, sourceLabel string) map[string]any {
	return map[string]any{
		"num": 0, "name": name, "stream_type": "live", "stream_id": id,
		"stream_icon": ch.Logo, "epg_channel_id": ch.ID, "source_name": sourceLabel,
		"added": "0", "is_adult": 0,
		"category_id": stableID("live-category:" + channelGroup(ch)), "custom_sid": "",
		"tv_archive": 0, "direct_source": fmt.Sprintf("%s/live/%s/%s/%d.ts", base, url.PathEscape(h.username), url.PathEscape(h.password), id),
		"tv_archive_duration": 0, "container_extension": "ts",
	}
}

func (h *Handler) vodCategories() []map[string]any {
	out := []map[string]any{{"category_id": vodLibraryCategoryID, "category_name": "Atlas Movie Library", "parent_id": 0}}
	if items := media.ListItems("video"); len(items) > 0 {
		out = append(out, map[string]any{"category_id": vodLocalCategoryID, "category_name": "Atlas Local Videos", "parent_id": 0})
	}
	return out
}

func (h *Handler) vodStreams(r *http.Request) []map[string]any {
	base := h.origin(r)
	out := make([]map[string]any, 0)
	for _, item := range config.Library().GetByType("movie") {
		if item.TMDBID <= 0 {
			continue
		}
		out = append(out, map[string]any{
			"num": len(out) + 1, "name": item.Title, "title": item.Title, "year": item.Year,
			"stream_type": "movie", "stream_id": item.TMDBID, "stream_icon": item.PosterURL,
			"rating": itemRating(item), "added": item.AddedAt.Unix(), "is_adult": 0,
			"category_id": vodLibraryCategoryID, "container_extension": "mp4",
			"direct_source": fmt.Sprintf("%s/movie/%s/%s/%d.mp4", base, url.PathEscape(h.username), url.PathEscape(h.password), item.TMDBID),
		})
	}
	for _, item := range media.ListItems("video") {
		id := localVideoID(item.ID)
		out = append(out, map[string]any{
			"num": len(out) + 1, "name": item.Name, "title": item.Name,
			"stream_type": "movie", "stream_id": id, "stream_icon": "", "rating": "0",
			"added": item.ModTime, "is_adult": 0, "category_id": vodLocalCategoryID,
			"container_extension": fileExtension(item.Name),
			"direct_source": fmt.Sprintf("%s/movie/%s/%s/%d%s", base, url.PathEscape(h.username), url.PathEscape(h.password), id, fileExtension(item.Name)),
		})
	}
	return out
}

func (h *Handler) seriesCategories() []map[string]any {
	if len(seriesItems()) == 0 {
		return []map[string]any{}
	}
	return []map[string]any{{"category_id": seriesLibraryCategoryID, "category_name": "Atlas Series & Anime", "parent_id": 0}}
}

func (h *Handler) seriesList() []map[string]any {
	items := seriesItems()
	out := make([]map[string]any, 0, len(items))
	for i, item := range items {
		seasons := make([]map[string]any, 0, len(item.Seasons))
		for _, season := range item.Seasons {
			if season.SeasonNumber > 0 {
				seasons = append(seasons, map[string]any{"air_date": "", "episode_count": season.EpisodeCount, "id": season.SeasonNumber, "name": fmt.Sprintf("Season %d", season.SeasonNumber), "season_number": season.SeasonNumber})
			}
		}
		out = append(out, map[string]any{
			"num": i + 1, "name": item.Title, "series_id": item.TMDBID, "cover": item.PosterURL,
			"plot": item.Overview, "cast": "", "director": "", "genre": "", "releaseDate": item.Year,
			"last_modified": strconv.FormatInt(item.AddedAt.Unix(), 10), "rating": "0", "rating_5based": 0,
			"backdrop_path": []string{item.BackdropURL}, "youtube_trailer": "", "episode_run_time": "",
			"category_id": seriesLibraryCategoryID, "seasons": seasons,
		})
	}
	return out
}

func (h *Handler) vodInfo(ctx context.Context, rawID string) map[string]any {
	id, err := strconv.Atoi(strings.TrimSpace(rawID))
	if err != nil || id <= 0 {
		return map[string]any{}
	}
	if item, ok := config.Library().GetByTMDB("movie", id); ok {
		details, _ := providers.GetTMDBDetails(ctx, "movie", id)
		info := movieInfo(item, details)
		return map[string]any{"info": info, "movie_data": map[string]any{"stream_id": id, "name": item.Title, "title": item.Title, "year": item.Year, "added": item.AddedAt.Unix(), "category_id": vodLibraryCategoryID, "container_extension": "mp4"}}
	}
	for _, item := range media.ListItems("video") {
		if localVideoID(item.ID) == int64(id) {
			info := map[string]any{"name": item.Name, "title": item.Name, "stream_id": id, "movie_image": "", "plot": item.Folder, "rating": "0", "duration": "", "duration_secs": 0}
			return map[string]any{"info": info, "movie_data": map[string]any{"stream_id": id, "name": item.Name, "title": item.Name, "category_id": vodLocalCategoryID, "container_extension": fileExtension(item.Name)}}
		}
	}
	return map[string]any{}
}

func (h *Handler) seriesInfo(r *http.Request, rawID string) map[string]any {
	ctx := r.Context()
	base := h.origin(r)
	id, err := strconv.Atoi(strings.TrimSpace(rawID))
	if err != nil || id <= 0 {
		return map[string]any{}
	}
	item, ok := config.Library().GetByTMDB("series", id)
	if !ok {
		return map[string]any{}
	}
	details, _ := providers.GetTMDBDetails(ctx, item.Type, id)
	seasonRows := make([]providers.TMDBSeason, 0, len(item.Seasons))
	if details != nil && len(details.Seasons) > 0 {
		seasonRows = details.Seasons
	} else {
		for _, season := range item.Seasons {
			seasonRows = append(seasonRows, providers.TMDBSeason{SeasonNumber: season.SeasonNumber, EpisodeCount: season.EpisodeCount, Name: fmt.Sprintf("Season %d", season.SeasonNumber)})
		}
	}
	episodes := make(map[string][]map[string]any)
	seasons := make([]map[string]any, 0, len(seasonRows))
	for _, season := range seasonRows {
		if season.SeasonNumber <= 0 {
			continue
		}
		seasons = append(seasons, map[string]any{"season_number": season.SeasonNumber, "name": season.Name, "episode_count": season.EpisodeCount})
		eps, e := providers.GetTMDBSeasonEpisodes(ctx, id, season.SeasonNumber)
		if e != nil {
			continue
		}
		rows := make([]map[string]any, 0, len(eps))
		for _, ep := range eps {
			epID := seriesEpisodeID(id, ep.SeasonNumber, ep.EpisodeNumber)
			rows = append(rows, map[string]any{
				"id": epID, "episode_num": ep.EpisodeNumber,
				"title": ep.Name, "container_extension": "mp4",
				"direct_source": fmt.Sprintf("%s/series/%s/%s/%d.mp4", base, url.PathEscape(h.username), url.PathEscape(h.password), epID),
				"info": map[string]any{
					"movie_image": tmdbStill(ep.StillPath), "plot": ep.Overview, "releasedate": ep.AirDate,
					"rating": strconv.FormatFloat(ep.VoteAverage, 'f', 1, 64), "duration_secs": 0,
					"tmdb_id": ep.ID,
				}, "season": ep.SeasonNumber,
			})
		}
		episodes[strconv.Itoa(season.SeasonNumber)] = rows
	}
	return map[string]any{"info": map[string]any{
		"name": item.Title, "cover": item.PosterURL, "plot": item.Overview, "cast": "", "director": "",
		"genre": "", "releaseDate": item.Year, "last_modified": strconv.FormatInt(item.AddedAt.Unix(), 10),
		"rating": "0", "backdrop_path": []string{item.BackdropURL}, "youtube_trailer": "",
		"episode_run_time": "", "category_id": seriesLibraryCategoryID,
	}, "episodes": episodes, "seasons": seasons}
}

func (h *Handler) handlePlaylist(w http.ResponseWriter, r *http.Request) {
	base := h.origin(r)
	w.Header().Set("Content-Type", "audio/x-mpegurl; charset=utf-8")
	w.Header().Set("Content-Disposition", `inline; filename="atlas-xtream.m3u"`)
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	for _, ch := range live.GetVisibleChannels(r.Context()) {
		for _, option := range liveSourceOptions(ch) {
			name := channelName(ch)
			if option.label != "" {
				name += " · " + option.label
			}
			writeXtreamLiveM3URow(&b, base, h.username, h.password, ch, option.id, name)
		}
	}
	for _, item := range config.Library().GetByType("movie") {
		if item.TMDBID <= 0 {
			continue
		}
		fmt.Fprintf(&b, "#EXTINF:-1 tvg-id=\"tmdb-%d\" tvg-name=\"%s\" tvg-logo=\"%s\" group-title=\"Atlas Movies\",%s\n%s/movie/%s/%s/%d.mp4\n",
			item.TMDBID, m3uAttr(item.Title), m3uAttr(item.PosterURL), m3uAttr(item.Title), base, url.PathEscape(h.username), url.PathEscape(h.password), item.TMDBID)
	}
	for _, item := range media.ListItems("video") {
		id := localVideoID(item.ID)
		fmt.Fprintf(&b, "#EXTINF:-1 tvg-name=\"%s\" group-title=\"Atlas Local Videos\",%s\n%s/movie/%s/%s/%d%s\n",
			m3uAttr(item.Name), m3uAttr(item.Name), base, url.PathEscape(h.username), url.PathEscape(h.password), id, fileExtension(item.Name))
	}
	_, _ = w.Write([]byte(b.String()))
}

func writeXtreamLiveM3URow(b *strings.Builder, baseURL, username, password string, ch live.Channel, streamID int64, displayName string) {
	fmt.Fprintf(b, "#EXTINF:-1 tvg-id=\"%s\" tvg-name=\"%s\" tvg-logo=\"%s\" group-title=\"%s\",%s\n%s/live/%s/%s/%d.ts\n",
		m3uAttr(ch.ID), m3uAttr(channelName(ch)), m3uAttr(ch.Logo), m3uAttr(channelGroup(ch)), m3uAttr(displayName), baseURL,
		url.PathEscape(username), url.PathEscape(password), streamID)
}

func (h *Handler) handleXMLTV(w http.ResponseWriter, r *http.Request) {
	if h.guide == nil {
		http.Error(w, "XMLTV guide unavailable", http.StatusServiceUnavailable)
		return
	}
	clone := r.Clone(r.Context())
	u := *r.URL
	u.Path = "/guide.xml"
	clone.URL = &u
	h.guide.ServeHTTP(w, clone)
}

func (h *Handler) handleLiveStream(w http.ResponseWriter, r *http.Request) {
	if h.live == nil {
		http.Error(w, "live streaming unavailable", http.StatusServiceUnavailable)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.EscapedPath(), "/"), "/")
	if len(parts) != 4 {
		http.NotFound(w, r)
		return
	}
	id, err := parseStreamID(parts[3])
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var channel *live.Channel
	var source string
	for _, ch := range live.GetVisibleChannels(r.Context()) {
		if selected, ok := liveStreamSource(ch, id); ok {
			copy := ch
			channel = &copy
			source = selected
			break
		}
	}
	if channel == nil {
		http.NotFound(w, r)
		return
	}
	q := url.Values{"id": []string{channel.ID}}
	if source != "" {
		q.Set("source", source)
		q.Set("force_source", "1")
	}
	clone := withQuery(r, q)
	h.live.ServeHTTP(w, clone)
}

func (h *Handler) handleMovieStream(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.EscapedPath(), "/"), "/")
	if len(parts) != 4 {
		http.NotFound(w, r)
		return
	}
	id, err := parseStreamID(parts[3])
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if item, ok := config.Library().GetByTMDB("movie", int(id)); ok {
		q := resolverQuery(item, "movie", 1, 1)
		if h.resolver == nil {
			http.Error(w, "stream resolver unavailable", http.StatusServiceUnavailable)
			return
		}
		clone := withQuery(r, q)
		h.resolver.HandleResolve(w, clone)
		return
	}
	for _, item := range media.ListItems("video") {
		if localVideoID(item.ID) == id {
			h.handleLocalVideo(w, r, item)
			return
		}
	}
	http.NotFound(w, r)
}

func (h *Handler) handleEpisodeStream(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.EscapedPath(), "/"), "/")
	if len(parts) != 4 {
		http.NotFound(w, r)
		return
	}
	id, err := parseStreamID(parts[3])
	if err != nil {
		http.NotFound(w, r)
		return
	}
	tmdbID, season, episode, ok := decodeSeriesEpisodeID(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	item, found := config.Library().GetByTMDB("series", tmdbID)
	if !found || h.resolver == nil {
		http.NotFound(w, r)
		return
	}
	clone := withQuery(r, resolverQuery(item, item.Type, season, episode))
	h.resolver.HandleResolve(w, clone)
}

func (h *Handler) handleLocalVideo(w http.ResponseWriter, r *http.Request, item media.Item) {
	if h.mediaFile == nil {
		http.Error(w, "local media unavailable", http.StatusServiceUnavailable)
		return
	}
	clone := r.Clone(r.Context())
	u := *r.URL
	u.Path = "/media/file/" + url.PathEscape(item.ID) + "/" + url.PathEscape(item.Name)
	clone.URL = &u
	h.mediaFile.ServeHTTP(w, clone)
}

func resolverQuery(item config.LibraryItem, mediaType string, season, episode int) url.Values {
	q := url.Values{}
	q.Set("type", mediaType)
	q.Set("tmdb_id", strconv.Itoa(item.TMDBID))
	q.Set("title", item.Title)
	q.Set("original_title", item.OriginalTitle)
	q.Set("year", item.Year)
	q.Set("season", strconv.Itoa(season))
	q.Set("episode", strconv.Itoa(episode))
	if item.SelectedProvider != "" && item.SelectedProvider != "auto" {
		q.Set("provider", item.SelectedProvider)
	}
	return q
}

func seriesEpisodeID(tmdbID, season, episode int) int64 {
	return int64(tmdbID)*seriesEpisodeBase + int64(season)*seriesEpisodePart + int64(episode)
}

func decodeSeriesEpisodeID(id int64) (tmdbID, season, episode int, ok bool) {
	if id <= 0 {
		return 0, 0, 0, false
	}
	tmdbID = int(id / seriesEpisodeBase)
	part := id % seriesEpisodeBase
	season, episode = int(part/seriesEpisodePart), int(part%seriesEpisodePart)
	return tmdbID, season, episode, tmdbID > 0 && season > 0 && episode > 0 && season < int(seriesEpisodeBase/seriesEpisodePart) && episode < int(seriesEpisodePart)
}

func seriesItems() []config.LibraryItem {
	out := append(config.Library().GetByType("series"), config.Library().GetByType("anime")...)
	return out
}

func channelName(ch live.Channel) string {
	if strings.TrimSpace(ch.CustomName) != "" {
		return ch.CustomName
	}
	return ch.Name
}

func channelGroup(ch live.Channel) string {
	if strings.TrimSpace(ch.CustomGroup) != "" {
		return ch.CustomGroup
	}
	if strings.TrimSpace(ch.CleanGroup) != "" {
		return ch.CleanGroup
	}
	return "Live TV"
}

func sourceDisplayLabel(ch live.Channel, choice live.SourceChoice) string {
	label := strings.TrimSpace(choice.Label)
	sourceURL := strings.TrimSpace(choice.URL)
	if label != "" && !strings.EqualFold(label, "Seçili") {
		if strings.EqualFold(label, "Ana Kaynak") && sourceURL == strings.TrimSpace(ch.StreamURL) {
			return "Resmi Akış"
		}
		return label
	}
	for _, named := range ch.NamedSources {
		if strings.TrimSpace(named.URL) == sourceURL && strings.TrimSpace(named.Name) != "" {
			return strings.TrimSpace(named.Name)
		}
	}
	if strings.TrimSpace(ch.StreamURL) == sourceURL {
		return "Ana Kaynak"
	}
	for i, backup := range ch.Backups {
		if strings.TrimSpace(backup) == sourceURL {
			if len(ch.Backups) == 1 {
				return "Yedek"
			}
			return fmt.Sprintf("Yedek %d", i+1)
		}
	}
	if label != "" {
		return label
	}
	return "Kaynak"
}

func liveStreamID(ch live.Channel) int64 { return stableID("live:" + ch.ID) }

func liveSourceStreamID(ch live.Channel, sourceURL string) int64 {
	return stableID("live-source-url:" + ch.ID + "\x00" + strings.TrimSpace(sourceURL))
}

func liveNamedSourceStreamID(ch live.Channel, sourceLabel string) int64 {
	return stableID("live-source-name:" + ch.ID + "\x00" + strings.ToLower(strings.TrimSpace(sourceLabel)))
}

type liveSourceOption struct {
	id         int64
	label      string
	preference string
}

func liveSourceOptions(ch live.Channel) []liveSourceOption {
	options := make([]liveSourceOption, 0, 1+len(ch.Backups)+len(ch.NamedSources))
	seenPreferences := make(map[string]bool)
	labelCounts := make(map[string]int)
	add := func(label, preference string, id int64) {
		label = strings.TrimSpace(label)
		preference = strings.TrimSpace(preference)
		preferenceKey := strings.ToLower(preference)
		if label == "" || preference == "" || seenPreferences[preferenceKey] {
			return
		}
		seenPreferences[preferenceKey] = true
		labelKey := strings.ToLower(label)
		labelCounts[labelKey]++
		if labelCounts[labelKey] > 1 {
			label = fmt.Sprintf("%s (%d)", label, labelCounts[labelKey])
		}
		options = append(options, liveSourceOption{id: id, label: label, preference: preference})
	}

	for _, choice := range live.ChannelSourceChoices(ch) {
		if strings.TrimSpace(choice.URL) == "" {
			continue
		}
		// Kool play URLs in the channel catalog are identifiers/placeholders; the
		// actual pool URLs are signed and resolved only when playback begins.
		if ch.HasKool && strings.TrimSpace(choice.URL) == strings.TrimSpace(ch.StreamURL) && live.GetKoolKeyByURLOrID(choice.URL) != "" {
			continue
		}
		label := sourceDisplayLabel(ch, choice)
		add(label, choice.URL, liveSourceStreamID(ch, choice.URL))
	}

	if ch.HasKool {
		key := live.GetKoolKeyByURLOrID(ch.StreamURL)
		if key == "" {
			key = live.ExtractCanonicalKey(ch.ID)
		}
		if !live.HasKoolKey(key) {
			key = live.ExtractCanonicalKey(ch.Name)
		}
		poolLabels := live.KoolSourceLabels(key)
		if len(poolLabels) == 0 && strings.Contains(strings.ToLower(ch.StreamURL), "/live/play/") {
			poolLabels = []string{"Kool S1"}
		}
		for _, label := range poolLabels {
			add(label, label, liveNamedSourceStreamID(ch, label))
		}
	}

	if ch.IsSport {
		mapping := live.FindSportChannelMapping(ch.ID)
		if mapping == nil {
			mapping = live.FindSportChannelMapping(ch.Name)
		}
		if mapping != nil {
			if mapping.MahsunSports != "" {
				add("MahsunSports", "MahsunSports", liveNamedSourceStreamID(ch, "MahsunSports"))
			}
			if mapping.AlemdarSport != "" {
				add("AlemdarSport", "AlemdarSport", liveNamedSourceStreamID(ch, "AlemdarSport"))
			}
			if mapping.Taraftarium != "" {
				add("Taraftarium24", "Taraftarium24", liveNamedSourceStreamID(ch, "Taraftarium24"))
			}
			if mapping.ArdaSports != "" {
				add("ArdaSports", "ArdaSports", liveNamedSourceStreamID(ch, "ArdaSports"))
			}
			if mapping.PapazSports != "" {
				add("PapazSports", "PapazSports", liveNamedSourceStreamID(ch, "PapazSports"))
			}
		}
	}

	if len(options) == 0 {
		return []liveSourceOption{{id: liveStreamID(ch)}}
	}
	return options
}

func liveStreamSource(ch live.Channel, streamID int64) (string, bool) {
	if liveStreamID(ch) == streamID {
		return "", true
	}
	for _, option := range liveSourceOptions(ch) {
		if option.id == streamID {
			return option.preference, true
		}
	}
	return "", false
}

func localVideoID(id string) int64 {
	// Keep local file IDs away from normal TMDB IDs while staying within a
	// signed 32-bit range accepted by older IPTV clients.
	return 1_000_000_000 + stableID("local-video:"+id)%900_000_000
}

func stableID(key string) int64 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	id := int64(h.Sum32() & 0x7fffffff)
	if id == 0 {
		return 1
	}
	return id
}

func parseStreamID(raw string) (int64, error) {
	base := strings.TrimSpace(raw)
	if dot := strings.LastIndexByte(base, '.'); dot >= 0 {
		base = base[:dot]
	}
	id, err := strconv.ParseInt(base, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid stream id")
	}
	return id, nil
}

func itemRating(item config.LibraryItem) string {
	if item.TMDBID <= 0 {
		return "0"
	}
	return "0"
}

func movieInfo(item config.LibraryItem, details *providers.TMDBFullDetails) map[string]any {
	info := map[string]any{
		"name": item.Title, "title": item.Title, "year": item.Year, "stream_id": item.TMDBID,
		"movie_image": item.PosterURL, "cover": item.PosterURL, "plot": item.Overview,
		"rating": "0", "duration": "", "duration_secs": 0,
	}
	if details != nil {
		info["genre"] = strings.Join(details.Genres, ", ")
		info["rating"] = strconv.FormatFloat(details.Rating, 'f', 1, 64)
		info["duration_secs"] = details.Runtime * 60
		info["duration"] = fmt.Sprintf("%02d:%02d:%02d", details.Runtime/60, details.Runtime%60, 0)
		info["plot"] = details.Overview
		info["releasedate"] = details.Year
	}
	return info
}

func fileExtension(filename string) string {
	name := strings.ToLower(strings.TrimSpace(filename))
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		ext := name[i:]
		if len(ext) <= 8 {
			return ext
		}
	}
	return ".mp4"
}

func tmdbStill(path string) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	return "https://image.tmdb.org/t/p/w500" + path
}

func m3uAttr(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(s), "\r", " "), "\n", " ")
	return strings.ReplaceAll(s, `"`, "'")
}

func (h *Handler) origin(r *http.Request) string {
	if h.publicURL != "" {
		return h.publicURL
	}
	return origin(r)
}

func origin(r *http.Request) string {
	proto := "http"
	if r.TLS != nil || strings.EqualFold(strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0]), "https") {
		proto = "https"
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		return ""
	}
	return proto + "://" + host
}

func withQuery(r *http.Request, query url.Values) *http.Request {
	clone := r.Clone(r.Context())
	u := *r.URL
	u.RawQuery = query.Encode()
	clone.URL = &u
	return clone
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(value)
}

func sortStrings(values []string) {
	sort.Strings(values)
}
