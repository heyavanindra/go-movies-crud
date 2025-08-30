package main

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/mux"
	"log"
	"math/rand"
	"net/http"
	"strconv"
)

type Movies struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	Name string `json:"name"`
}

var movies []Movies

func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(movies)
}

func deleteMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	params := mux.Vars(r)
	for index, items := range movies {
		if items.ID == params["id"] {
			movies = append(movies[:index], movies[index+1:]...)
			break
		}
	}
	json.NewEncoder(w).Encode(movies)
}

func createMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	var movi Movies
	_ = json.NewDecoder(r.Body).Decode(&movi)
	movi.ID = strconv.Itoa(rand.Int())
	movies = append(movies, movi)
	json.NewEncoder(w).Encode(movi)
}

func updateMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	params := mux.Vars(r)
	for index, items := range movies {
		if items.ID == params["id"] {
			movies = append(movies[:index], movies[index+1:]...)
			var movi Movies
			_ = json.NewDecoder(r.Body).Decode(&movi)
			movi.ID = params["id"]
			movies = append(movies, movi)
			json.NewEncoder(w).Encode(movies)
			break
		}
	}
}

func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	params := mux.Vars(r)
	for _, items := range movies {
		if items.ID == params["id"] {
			json.NewEncoder(w).Encode(items)
			return
		}
	}
}

func main() {

	r := mux.NewRouter()
	tempDirector := &Director{Name: "Avanindra"}
	temp := Movies{ID: strconv.Itoa(rand.Int()), Isbn: "324", Title: "Intersteller", Director: tempDirector}
	movies = append(movies, temp)
	temp = Movies{ID: strconv.Itoa(rand.Int()), Isbn: "234", Title: "Gravity", Director: tempDirector}
	movies = append(movies, temp)
	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovies).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovies).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovies).Methods("DELETE")
	fmt.Printf("Starting server at 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
