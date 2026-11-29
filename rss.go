package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"time"

	"github.com/vitasukka/gator/internal/database"

	"github.com/google/uuid"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	client := &http.Client{}

	req, err := http.NewRequest(http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "gator")
	req.Header.Set("Accept", "application/xml")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var feed RSSFeed
	err = xml.Unmarshal(data, &feed)
	if err != nil {
		return nil, err
	}
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i, item := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(item.Title)
		feed.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}

	return &feed, nil

}

func scrapeFeeds(s *state) {
	next, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Printf("%v\n", err)
	}

	markFetchedParams := database.MarkFeedFetchedParams{
		ID:            next.ID,
		UpdatedAt:     time.Now(),
		LastFetchedAt: sql.NullTime{Time: time.Now()},
	}
	_, err = s.db.MarkFeedFetched(context.Background(), markFetchedParams)
	if err != nil {
		fmt.Printf("%v\n", err)
	}

	feed, err := fetchFeed(context.Background(), next.Url)
	if err != nil {
		fmt.Printf("%v\n", err)
	}

	for _, item := range feed.Channel.Item {
		t, err := getPostTime(item)
		if err != nil {
			continue
		}

		postParams := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{String: item.Description},
			PublishedAt: t,
			FeedID:      next.ID,
		}

		_, err = s.db.CreatePost(context.Background(), postParams)
		if err != nil {
			fmt.Printf("%v\n", err)
			continue
		}
	}

}

func getPostTime(item RSSItem) (time.Time, error) {
	timeLayouts := []string{time.RFC1123Z, time.RFC1123, time.ANSIC,
		time.DateOnly, time.DateTime, time.RFC822, time.RFC822Z}

	for _, layout := range timeLayouts {
		t, err := time.Parse(layout, item.PubDate)
		if err != nil {
			continue
		}
		return t, nil
	}
	return time.Time{}, fmt.Errorf("couldnt find matching time layout for %s", item.PubDate)
}
