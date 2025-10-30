package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

// Movie struct (unchanged)
type Movie struct {
	Title    string `json:"Title"`
	Year     string `json:"Year"`
	Actors   string `json:"Actors"`
	Plot     string `json:"Plot"`
	Director string `json:"Director"`
	imdbID   string `json:"imdbID"`
	Response string `json:"Response"`
	Error    string `json:"Error,omitempty"`
}

func fetchMovie(title string) (*Movie, error) {
	apiKey := os.Getenv("OMDB_API_KEY")
	if apiKey == "" {
		apiKey = "dc81584e"
		if apiKey == "" {
			return nil, fmt.Errorf("OMDB_API_KEY not set in .env or hardcoded fallback")
		}
	}

	url := fmt.Sprintf("http://www.omdbapi.com/?dc81584e=%s&t=%s&plot=short", apiKey, title)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %v", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response failed: %v", err)
	}

	var movie Movie
	if err := json.Unmarshal(body, &movie); err != nil {
		return nil, fmt.Errorf("JSON unmarshal failed: %v", err)
	}

	if movie.Response != "True" {
		return nil, fmt.Errorf("API error: %s", movie.Error)
	}

	return &movie, nil
}

func main() {
	// Load .env once at startup (global effect)
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found—using system env vars or hardcoded fallback")
	}

	movieTitle := "Inception"
	movie, err := fetchMovie(movieTitle)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// Use the movie data
	fmt.Printf("Movie: %s (%s)\n", movie.Title, movie.Year)
	fmt.Printf("Director: %s\n", movie.Director)
	fmt.Printf("Cast: %s\n", movie.Actors)
	fmt.Printf("Plot: %s\n", movie.Plot)
	fmt.Printf("IMDb ID: %s\n", movie.imdbID)
}
