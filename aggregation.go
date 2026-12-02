package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/embeque/bootdev-gator/internal/database"
)

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't fetch next feed to scrape: %v\n", err)
	}

	markFetchparams := database.MarkFeedFetchedParams{
		ID: feed.ID,
		LastFetchedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
	}
	err = s.db.MarkFeedFetched(context.Background(), markFetchparams)
	if err != nil {
		return fmt.Errorf("failed to mark the feed 'fetched': %v\n", err)
	}

	rssfeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("Failed to fetch the feedurl: %v\n", err)
	}

	// // instead of printing them
	// for _, item := range rssfeed.Channel.Item {
	// 	fmt.Printf("- %s\n", item.Title)
	// }

	for _, post := range rssfeed.Channel.Item {
		ptime, err := time.Parse(time.RFC1123Z, post.PubDate)
		if err != nil {
			return fmt.Errorf("ParsingError: couldn't parse time value: %v", err)
		}
		postparams := database.CreatePostParams{
			CreatedAt:   time.Now(),
			Title:       post.Title,
			Description: post.Description,
			Url:         post.Link,
			PublishedAt: sql.NullTime{
				Time:  ptime,
				Valid: true,
			},
			FeedID: feed.ID,
		}
		_, err = s.db.CreatePost(context.Background(), postparams)
		if err != nil {
			return fmt.Errorf("PostCreationError: %v", err)
		}
	}

	return nil
}
