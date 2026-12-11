package main

import (
	"context"
	"database/sql"
	"log"
	"rss_feed_aggregator/internal/database"
	"sync"
	"time"

	"github.com/google/uuid"
)

func startScrapping(db *database.Queries,concurrency int, timeBtwRequest time.Duration) {

	log.Printf("Scraping on %v goroutines every %v duration",concurrency,timeBtwRequest)
	ticker := time.NewTimer(timeBtwRequest)
	for ; ; <- ticker.C {
		feeds,err := db.GetNextFeedsToFetch(context.Background(),int32(concurrency))

		if err != nil {
			log.Println("Error fetching feeds:", err)
			continue
		}

		wg := &sync.WaitGroup{}

		for _,feed := range feeds {
			wg.Add(1)

			go scrapeFeed(db,wg,feed)

		}

		wg.Wait()
	}
}

func scrapeFeed(db *database.Queries,wg *sync.WaitGroup,feed database.Feed)  {
	defer wg.Done()
	_,err := db.MarkFeedAsFetched(context.Background(),feed.ID)

	if err != nil {
		log.Println("Error marking feed as fetched")
	}

	rssFeed,err := URLToRSSFeed(feed.Url)

	if err != nil {
		log.Println("Error fetching feed : ", err)
	}

	for _,item := range rssFeed.Channel.Item {
		description := sql.NullString{}

		if item.Description != "" {
			description.String = item.Description
			description.Valid = true
		}

		pubAt,err := time.Parse(time.RFC1123Z,item.PubDate)

		if err != nil {
			log.Printf("Error parsing date %v with err %v",item.PubDate,err)
			continue
		}

		_,err = db.CreatePost(context.Background(),database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Title: item.Title,
			Url: item.Link,
			Description: description,
			PublishedAt: pubAt,
			FeedID: feed.ID,
		})

		if err != nil {
			log.Panicln("Error creating post:",err)
		}
		
		log.Println("Found post",item.Title,"on feed",feed.FeedName)
	}

	log.Printf("Feed %v collected, %v posts found",feed.FeedName,len(rssFeed.Channel.Item))
}