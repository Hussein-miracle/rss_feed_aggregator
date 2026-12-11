package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rss_feed_aggregator/internal/database"
	"time"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
)

func (apiConfig *ApiConfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {

	type Parameters struct {
		FeedID uuid.UUID `json:"feed_id"`
	}

	decoder := json.NewDecoder(r.Body)

	params := Parameters{}

	err := decoder.Decode(&params)
	
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error parsing json: %v", err))
		return
	}

	feed_follow, err := apiConfig.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		FeedID: params.FeedID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID: user.ID,
		ID: uuid.New(),
	})

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating a feed: %v", err))
		return
	}

	respondWithJSON(w, 201,convertDatabaseFeedFollowToFeedFollow(feed_follow))
}




func (apiConfig *ApiConfig) handlerGetFeedFollows(w http.ResponseWriter, r *http.Request, user database.User) {

	feed_follows, err := apiConfig.DB.GetFeedFollows(r.Context(),user.ID)

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating a feed: %v", err))
		return
	}

	respondWithJSON(w, 201,convertDatabaseFeedFollowsToFeedFollows(feed_follows))
}




func (apiConfig *ApiConfig) handlerDeleteFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {

	feedFollowIdString := chi.URLParam(r,"feedFollowId")

	feedFollowId,err := uuid.Parse(feedFollowIdString)

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error parsing url params: %v", err))
		return
	}

	err = apiConfig.DB.DeleteFeedFollow(r.Context(),database.DeleteFeedFollowParams{
		ID: feedFollowId,
		UserID: user.ID,
	})

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error deleting a feed: %v", err))
		return
	}

	respondWithJSON(w, 204,struct{}{})
}