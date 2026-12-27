package xtream

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"anthology-dav/live"
)

func TestPlayerAPIAuthenticationAndStatus(t *testing.T) {
	h := NewHandler("client", "secret", "", nil, nil, nil, nil)
	r := httptest.NewRequest(http.MethodGet, "/player_api.php?username=client&password=secret", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("valid credentials status = %d, want 200: %s", w.Code, w.Body.String())
	}
	var body struct {
		UserInfo struct {
			Auth int `json:"auth"`
		} `json:"user_info"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.UserInfo.Auth != 1 {
		t.Fatalf("auth = %d, want 1", body.UserInfo.Auth)
	}

	bad := httptest.NewRequest(http.MethodGet, "/player_api.php?username=client&password=wrong", nil)
	badW := httptest.NewRecorder()
	h.ServeHTTP(badW, bad)
	if badW.Code != http.StatusUnauthorized {
		t.Fatalf("invalid credentials status = %d, want 401", badW.Code)
	}
}

func TestXtreamDisabledWhenCredentialsMissing(t *testing.T) {
	h := NewHandler("", "", "", nil, nil, nil, nil)
	r := httptest.NewRequest(http.MethodGet, "/player_api.php?username=x&password=y", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("disabled endpoint status = %d, want 404", w.Code)
	}
}

func TestSeriesEpisodeIDRoundTrip(t *testing.T) {
	id := seriesEpisodeID(1396, 2, 7)
	tmdbID, season, episode, ok := decodeSeriesEpisodeID(id)
	if !ok || tmdbID != 1396 || season != 2 || episode != 7 {
		t.Fatalf("decoded episode = (%d, %d, %d, %t), want (1396, 2, 7, true)", tmdbID, season, episode, ok)
	}
	if _, _, _, ok := decodeSeriesEpisodeID(1000000); ok {
		t.Fatal("invalid episode id was accepted")
	}
}

func TestLiveSourceStreamIDsSelectSpecificAlternative(t *testing.T) {
	ch := live.Channel{
		ID:        "tv:news.example",
		StreamURL: "https://streams.example/main.m3u8",
		NamedSources: []live.NamedSource{
			{Name: "Kool S1", URL: "https://streams.example/kool-s1.m3u8"},
			{Name: "Resmi Akış", URL: "https://streams.example/official.m3u8"},
		},
	}
	choices := live.ChannelSourceChoices(ch)
	if len(choices) != 3 {
		t.Fatalf("got %d source choices, want 3", len(choices))
	}
	seen := make(map[int64]bool)
	for _, choice := range choices {
		id := liveSourceStreamID(ch, choice.URL)
		if seen[id] {
			t.Fatalf("source stream ID %d collided", id)
		}
		seen[id] = true
		got, ok := liveStreamSource(ch, id)
		if !ok || got != choice.URL {
			t.Fatalf("stream ID %d resolved to (%q, %t), want %q", id, got, ok, choice.URL)
		}
	}
	if _, ok := liveStreamSource(ch, liveStreamID(ch)); !ok {
		t.Fatal("legacy channel stream ID stopped resolving")
	}
	if got := sourceDisplayLabel(ch, choices[1]); got != "Kool S1" {
		t.Fatalf("named source label = %q, want Kool S1", got)
	}
}

func TestLiveSourceOptionsIncludeDynamicKoolAndSportsPools(t *testing.T) {
	ch := live.Channel{
		ID: "tv:trt1.tr", Name: "TRT 1", HasKool: true, IsSport: true,
		NamedSources: []live.NamedSource{{Name: "Kool S1", URL: "https://streams.example/kool-s1-custom.m3u8"}},
	}
	options := liveSourceOptions(ch)
	labels := make(map[string]bool)
	for _, option := range options {
		labels[option.label] = true
		if got, ok := liveStreamSource(ch, option.id); !ok || got != option.preference {
			t.Fatalf("option %q resolved to (%q, %t), want %q", option.label, got, ok, option.preference)
		}
	}
	if !labels["Kool S1"] || !labels["Kool S1 (2)"] {
		t.Fatalf("both configured and dynamic Kool S1 options should be listed; options: %+v", options)
	}
	if !labels["AlemdarSport"] {
		t.Fatalf("dynamic sports option missing; options: %+v", options)
	}
}
