package main

import (
	"rss_feed_aggregator/internal/database"
	"time"

	"github.com/google/uuid"
)


type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name      string    `json:"name"`
	ApiKey    string		`json:"api_key"`
}


func convertDatabaseUserToUser(dbUser database.User) User {
	return User {
		ID: dbUser.ID,
		Name: dbUser.Name,
		UpdatedAt: dbUser.UpdatedAt,
		CreatedAt: dbUser.CreatedAt,
		ApiKey: dbUser.ApiKey,
	}
}



type Feed struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	FeedName      string    `json:"feed_name"`
	Url       string    `json:"url"`
	UserID    uuid.UUID `json:"user_id"` // Clean uuid.UUID type
}


func convertDatabaseFeedToFeed(dbFeed database.Feed) Feed {
	return Feed {
		ID: dbFeed.ID,
		FeedName: dbFeed.FeedName,
		UpdatedAt: dbFeed.UpdatedAt,
		CreatedAt: dbFeed.CreatedAt,
		Url: dbFeed.Url,
		UserID: dbFeed.UserID,
	}
}


func convertDatabaseFeedsToFeeds(dbFeeds []database.Feed) []Feed {
	feeds := []Feed{}

	for _,dbFeed := range dbFeeds {
		feeds = append(feeds, convertDatabaseFeedToFeed(dbFeed))
	}

	return  feeds
}



type FeedFollow struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    uuid.UUID `json:"user_id"`
	FeedID    uuid.UUID `json:"feed_id"`
}


func convertDatabaseFeedFollowToFeedFollow(dbFeedFollow database.FeedFollow) FeedFollow {
	return FeedFollow {
		ID: dbFeedFollow.ID,
		FeedID: dbFeedFollow.FeedID,
		UpdatedAt: dbFeedFollow.UpdatedAt,
		CreatedAt: dbFeedFollow.CreatedAt,
		UserID: dbFeedFollow.UserID,
	}
}



func convertDatabaseFeedFollowsToFeedFollows(dbFeedFollows []database.FeedFollow) []FeedFollow {
	feed_follows := []FeedFollow{}

	for _,feed_follow := range dbFeedFollows {
		feed_follows = append(feed_follows, convertDatabaseFeedFollowToFeedFollow(feed_follow))
	}
	return feed_follows
}


type Post struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Title       string  `json:"title"`
	Description *string   `json:"description"`
	PublishedAt time.Time `json:"published_at"`
	Url         string `json:"url"`
	FeedID      uuid.UUID `json:"feed_id"`
}


func convertDatabasePostToPost(post database.Post) Post  {
	var desc *string
	if post.Description.Valid {
		desc = &post.Description.String
	}
	return Post{
		ID: post.ID,
		FeedID: post.FeedID,
		Url: post.Url,
		Title: post.Title,
		UpdatedAt: post.UpdatedAt,
		CreatedAt: post.CreatedAt,
		PublishedAt: post.PublishedAt,
		Description: desc,
	}
}


func convertDatabasePostsToPosts(dbPosts []database.Post) []Post {
	posts := []Post{}

	for _,dbPost := range dbPosts {
		posts = append(posts, convertDatabasePostToPost(dbPost))
	}

	return  posts
}
