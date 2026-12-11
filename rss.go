package main

import (
	"encoding/xml"
	"io"
	"net/http"
	"time"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Language    string    `xml:"Language"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pub_date"`
}

func URLToRSSFeed(url string) (RSSFeed, error) {
	httpClient := http.Client{
		Timeout: time.Second * 10,
	}

	response,err := httpClient.Get(url)

	if err != nil {
		return RSSFeed {},err
	}

	defer response.Body.Close()

	ioBytes,err := io.ReadAll(response.Body)

	if err != nil {
		return RSSFeed {},err
	}

	rssFeed := RSSFeed {}

	err = xml.Unmarshal(ioBytes,&rssFeed)

	return rssFeed,nil
}