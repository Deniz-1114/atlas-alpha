# Xtream Codes compatibility

The shipped desktop executable and Docker image expose the common Xtream Codes client API using Atlas's existing configured content. Their default Xtream username and password are both `atlas`. Change them before exposing the server beyond a trusted network:

```sh
XTREAM_USERNAME=viewer
XTREAM_PASSWORD='use-a-long-random-password'
```

The variables work with Docker (`docker run -e XTREAM_USERNAME=... -e XTREAM_PASSWORD=...`) and with desktop executables. The executable also accepts `--xtream-username` and `--xtream-password` flags, which take precedence over the environment. If Atlas is behind a reverse proxy or needs to publish a different client-facing address, configure `ANTHOLOGY_PUBLIC_URL` (or `--public-url`) so generated stream links use the externally reachable base URL.

Use the server base URL and credentials in an Xtream-compatible player. Common endpoints are:

- `/player_api.php?username=...&password=...` — authentication, live/VOD/series categories and listings, VOD info, and series info.
- `/get.php?username=...&password=...&type=m3u_plus` — M3U playlist.
- `/xmltv.php?username=...&password=...` — Atlas XMLTV guide.

The playlist and live-stream API expose configured channel sources plus stable choices for dynamically resolved Kool and sports-provider pools, each as a separately labeled entry. Those dynamic streams are resolved only when playback starts, so the listing does not need to fetch expiring URLs for every channel. IPTV clients can switch sources by choosing the matching channel/source row. The playlist also includes movies and local videos currently in the Atlas library; API VOD/series catalog entries come from the Atlas library. Playback delegates to Atlas's existing live-channel handling, local media handler, and configured stream resolver; the feature does not supply media or add providers. XMLTV data comes from the existing Atlas guide. Routes continue to honor the configured LAN IP allowlist, if enabled.

This is a compatibility surface for common Xtream clients, not a claim of implementing every Xtream Codes extension. It does not support account provisioning, user/connection management, catch-up archives, or live EPG-programme search beyond Atlas's existing guide.
