package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Pascal-Adrian/RssParser/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		Name   string    `json:"name"`
		Url    string    `json:"url"`
		UserID uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)

	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Invalid request payload: %v", err))
		return
	}

	feed, err := apiCfg.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      params.Name,
		Url:       params.Url,
		UserID:    user.ID,
	})
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Failed to create feed: %v", err))
		return
	}

	respondWithJSON(w, 201, databaseToFeed(feed))
}

func (apiCfg *apiConfig) handlerGetFeedById(w http.ResponseWriter, r *http.Request) {
	feeds, err := apiCfg.DB.GetFeeds(r.Context())
	if err != nil {
		respondWithError(w, 404, fmt.Sprintf("No feeds found: %v", err))
		return
	}

	respondWithJSON(w, 200, databaseToFeeds(feeds))
}
