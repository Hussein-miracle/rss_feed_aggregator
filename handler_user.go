package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rss_feed_aggregator/internal/database"
	"time"

	"github.com/google/uuid"
)

func (apiConfig *ApiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {

	type Parameters struct {
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)

	params := Parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error parsing json: %v", err))
		return
	}

	user, err := apiConfig.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      params.Name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating a user: %v", err))
		return
	}

	respondWithJSON(w, 201, convertDatabaseUserToUser(user))
}

func (apiConfig *ApiConfig) handlerGetUser(w http.ResponseWriter, r *http.Request, user database.User) {
	respondWithJSON(w, 200, convertDatabaseUserToUser(user))
}

func (apiConfig *ApiConfig) handlerGetPostsForUser(w http.ResponseWriter, r *http.Request, user database.User) {
	posts, err := apiConfig.DB.GetPostsForUser(r.Context(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  10,
	})

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error fetching posts for user: %v", err))
		return
	}

	respondWithJSON(w, 200, convertDatabasePostsToPosts(posts))
}
