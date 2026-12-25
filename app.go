package main

import (
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"encoding/json"
	"github.com/gorilla/mux"
	"github.com/go-openapi/runtime/middleware"
	"strings"
	"github.com/gobuffalo/packr/v2"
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

func handleRequests() {
	box := packr.New("someBoxName", "./public")

	s, err := box.FindString("swagger.yaml")
  if err != nil {
    log.Fatal(err)
  }
  fmt.Println(s)

	myRouter := mux.NewRouter().StrictSlash(true)
	myRouter.HandleFunc("/api/v0/song/", returnSingleSong).Methods(http.MethodGet)
	myRouter.Handle("/swagger.yaml", http.FileServer(box))
	opts := middleware.SwaggerUIOpts{SpecURL: "swagger.yaml"}
	sh := middleware.SwaggerUI(opts, nil)
	myRouter.Handle("/docs", sh)
	log.Fatal(http.ListenAndServe(":8080", myRouter))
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
		errorMessage := fmt.Sprintln("The high_note provided:", r.URL.Query().Get("high_note"), "is not valid. Use a note like C, F# or Bb. In a URL, write # as %23.")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(CommonError{Status: 400, Message: errorMessage})
		return
	}

	// parse title to change - to spaces and lowercase everything
	for _, song := range Songs {
		if strings.ToLower(song.Title) == strings.ToLower(title) {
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
    handleRequests()
}
