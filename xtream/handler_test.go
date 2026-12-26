package xtream

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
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
