package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"encoding/json"
	"github.com/gorilla/mux"
	"github.com/go-openapi/runtime/middleware"
	"strings"
	"unicode"
)

// swagger:response Song
type Song struct {
	// in: string
	Title string `json:"title"`
	Key string `json:"key"`
	HighNote string `json:"high_note"`
	FirstChord string `json:"first_chord"`
	// False until someone has checked the key, high note and first chord against a chart
	Verified bool `json:"verified"`
}

// swagger:response CommonError
type CommonError struct {
	// Status of the error
	// in: int64
	Status int64 `json:"status"`
	// Message of the error
	// in: string
	Message string `json:"message"`
}

//go:embed songs.json
var songsJSON []byte

// Songs is the library, loaded from songs.json at startup.
var Songs = mustLoadSongs(songsJSON)

func mustLoadSongs(data []byte) []Song {
	var songs []Song
	if err := json.Unmarshal(data, &songs); err != nil {
		log.Fatal("songs.json: ", err)
	}
	return songs
}

//go:embed public
var publicFiles embed.FS

func newRouter() http.Handler {
	public, err := fs.Sub(publicFiles, "public")
	if err != nil {
		log.Fatal(err)
	}

	myRouter := mux.NewRouter().StrictSlash(true)
	myRouter.HandleFunc("/api/v0/song/", returnSingleSong).Methods(http.MethodGet)
	myRouter.HandleFunc("/api/v0/songs/", returnAllSongs).Methods(http.MethodGet)
	opts := middleware.SwaggerUIOpts{SpecURL: "swagger.yaml"}
	sh := middleware.SwaggerUI(opts, nil)
	myRouter.Handle("/docs", sh)
	myRouter.PathPrefix("/").Handler(http.FileServer(http.FS(public)))
	return myRouter
}

// swagger:route GET /api/v0/songs/ SongsRequest
// List every song, moved to fit high_note when one is given
//
// responses:
//  200: []Song
//  400: CommonError
func returnAllSongs(w http.ResponseWriter, r *http.Request) {
	songs := Songs
	if note := r.URL.Query().Get("high_note"); note != "" {
		high_note, ok := normalizeNote(note)
		if !ok {
			writeInvalidNote(w, note)
			return
		}
		songs = make([]Song, len(Songs))
		for i, song := range Songs {
			songs[i] = transposeSong(song, high_note)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(songs)
}

func writeInvalidNote(w http.ResponseWriter, note string) {
	errorMessage := fmt.Sprintln("The high_note provided:", note, "is not valid. Use a note like C, F# or Bb. In a URL, write # as %23.")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(CommonError{Status: 400, Message: errorMessage})
}

// simplifyTitle drops case, spaces and punctuation, so "holy holy holy" finds "Holy, Holy, Holy".
func simplifyTitle(title string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, title)
}

// swagger:route GET /api/v0/song/ SongRequest
// Get song
// 
// security:
// - apiKey: []
//
// responses:
//  200: Song
//  400: CommonError
func returnSingleSong(w http.ResponseWriter, r *http.Request){
	title := r.URL.Query().Get("title")
	high_note, ok := normalizeNote(r.URL.Query().Get("high_note"))
	if !ok {
		writeInvalidNote(w, r.URL.Query().Get("high_note"))
		return
	}

	for _, song := range Songs {
		if simplifyTitle(song.Title) == simplifyTitle(title) {
				json.NewEncoder(w).Encode(transposeSong(song, high_note))
			  return
		}
	}
	errorMessage := fmt.Sprintln("The song title provided", title, "is not in our library.")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(CommonError{Status: 400, Message: errorMessage})
}

// swagger:parameters SongRequest
type SongRequest struct {
	// Title of the song
	// in: query
	Title string `json:"title" validate:"required,min=2,max=100,alpha_space"`
	// High note of singer, e.g. C, F# or Bb
	// in: query
	HighNote string `json:"high_note" validate:"required,min=1,max=1,alpha_space"`
}


func main() {
	fmt.Println("Starting..")
	log.Fatal(http.ListenAndServe(":8080", newRouter()))
}
