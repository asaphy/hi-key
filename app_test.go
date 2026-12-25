package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestTransposeSong(t *testing.T) {
	major := Song{Key: "G", HighNote: "C", FirstChord: "G"}
	tests := []struct {
		song                 Song
		highNote, key, chord string
	}{
		{major, "C", "G", "G"},
		{major, "D", "A", "A"},
		{major, "B", "F#", "F#"},
		{major, "Cb", "Gb", "Gb"},
		{major, "D#", "A#", "A#"},
		{major, "Eb", "Bb", "Bb"},
		{major, "Db", "Ab", "Ab"},
		{Song{Key: "G", HighNote: "D", FirstChord: "C"}, "C", "F", "Bb"},
		{Song{Key: "D", HighNote: "D", FirstChord: "Bm"}, "C", "C", "Am"},
		{Song{Key: "Em", HighNote: "D", FirstChord: "Em"}, "Bb", "Cm", "Cm"},
		{Song{Key: "Em", HighNote: "D", FirstChord: "Em"}, "E", "F#m", "F#m"},
	}
	for _, tt := range tests {
		got := transposeSong(tt.song, tt.highNote)
		if got.Key != tt.key || got.FirstChord != tt.chord || got.HighNote != tt.highNote {
			t.Errorf("transposeSong(%v, %s) = %v, want key %s, chord %s", tt.song, tt.highNote, got, tt.key, tt.chord)
		}
	}
}

func TestNormalizeNote(t *testing.T) {
	for in, want := range map[string]string{"c": "C", "b": "B", "bb": "Bb", "BB": "Bb", "f#": "F#", "Eb": "Eb"} {
		if got, ok := normalizeNote(in); !ok || got != want {
			t.Errorf("normalizeNote(%q) = %q, %v, want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "H", "C##", "Am", "é", "#"} {
		if got, ok := normalizeNote(in); ok {
			t.Errorf("normalizeNote(%q) = %q, want it rejected", in, got)
		}
	}
}

func TestSongLibrary(t *testing.T) {
	seen := map[string]bool{}
	for _, song := range Songs {
		title := strings.ToLower(song.Title)
		if title == "" || seen[title] {
			t.Errorf("empty or duplicate title %q", song.Title)
		}
		seen[title] = true
		if _, ok := normalizeNote(song.HighNote); !ok {
			t.Errorf("%s: bad high note %q", song.Title, song.HighNote)
		}
		for _, chord := range []string{song.Key, song.FirstChord} {
			if _, suffix, ok := splitChord(chord); !ok || (suffix != "" && suffix != "m") {
				t.Errorf("%s: bad key or chord %q", song.Title, chord)
			}
		}
		// Asking for a song's own high note must return it unchanged.
		if got := transposeSong(song, song.HighNote); got != song {
			t.Errorf("transposing to its own high note gave %v, want %v", got, song)
		}
	}
}

func TestReturnSingleSong(t *testing.T) {
	get := func(title, note string) *httptest.ResponseRecorder {
		q := url.Values{"title": {title}, "high_note": {note}}
		w := httptest.NewRecorder()
		returnSingleSong(w, httptest.NewRequest(http.MethodGet, "/api/v0/song/?"+q.Encode(), nil))
		return w
	}

	w := get("goodness of god", "eb")
	var got Song
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := Song{Title: "Goodness of God", Key: "Bb", HighNote: "Eb", FirstChord: "Bb", Verified: true}
	if w.Code != http.StatusOK || got != want {
		t.Errorf("got %d %v, want %v", w.Code, got, want)
	}
	if w := get("Goodness of God", "H"); w.Code != http.StatusBadRequest {
		t.Errorf("bad note: got %d, want 400", w.Code)
	}
	if w := get("No Such Song", "C"); w.Code != http.StatusBadRequest {
		t.Errorf("unknown song: got %d, want 400", w.Code)
	}
}

func TestTitleIgnoresPunctuation(t *testing.T) {
	w := httptest.NewRecorder()
	newRouter().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v0/song/?title=holy+holy+holy&high_note=C", nil))
	if w.Code != http.StatusOK {
		t.Errorf("got %d %s", w.Code, w.Body)
	}
}

func TestReturnAllSongs(t *testing.T) {
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		newRouter().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}
	for _, path := range []string{"/api/v0/songs/", "/api/v0/songs/?high_note=Bb"} {
		var got []Song
		if err := json.Unmarshal(get(path).Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != len(Songs) {
			t.Errorf("%s: got %d songs, want %d", path, len(got), len(Songs))
		}
		if path != "/api/v0/songs/" && got[0].HighNote != "Bb" {
			t.Errorf("%s: high note is %s", path, got[0].HighNote)
		}
	}
	if w := get("/api/v0/songs/?high_note=H"); w.Code != http.StatusBadRequest {
		t.Errorf("bad note: got %d, want 400", w.Code)
	}
	for _, path := range []string{"/", "/swagger.yaml", "/docs", "/fonts/bricolage-grotesque.woff2"} {
		if w := get(path); w.Code != http.StatusOK {
			t.Errorf("%s: got %d, want 200", path, w.Code)
		}
	}
}
