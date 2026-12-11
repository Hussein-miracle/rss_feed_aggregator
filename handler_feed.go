package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rss_feed_aggregator/internal/database"
	"time"

	"github.com/google/uuid"
)

func (apiConfig *ApiConfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User) {

	type Parameters struct {
		FeedName string `json:"feed_name"`
		Url string `json:"url"`
	}
	decoder := json.NewDecoder(r.Body)

	params := Parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error parsing json: %v", err))
		return
	}

	feed, err := apiConfig.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID:        uuid.New(),
		FeedName:      params.FeedName,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Url: params.Url,
		UserID: user.ID,
	})

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating a feed: %v", err))
		return
	}

	respondWithJSON(w, 201, convertDatabaseFeedToFeed(feed))
}



func (apiConfig *ApiConfig) handlerGetFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := apiConfig.DB.GetFeeds(r.Context())
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error fetching feeds: %v", err))
		return
	}
	respondWithJSON(w, 200, convertDatabaseFeedsToFeeds(feeds))
}