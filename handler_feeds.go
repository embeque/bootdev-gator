package main

import (
	"context"
	"fmt"
	"time"

	"github.com/embeque/gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	url := "https://www.wagslane.dev/index.xml"
	feed, err := fetchFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("FetchingError: cannot fetch feed due to:\n%v", err)
	}
	fmt.Println(feed)
	return nil
}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.arguments) < 2 {
		return fmt.Errorf("ArgumentError: 'addfeed' needs two arguments only - name - url")
	}

	name, url := cmd.arguments[0], cmd.arguments[1]

	user, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
	if err != nil {
		return fmt.Errorf("GetUserError: %v", err)
	}

	_, err = fetchFeed(context.Background(), url)

	feedparams := database.CreateFeedParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	}
	feed, err := s.db.CreateFeed(context.Background(), feedparams)
	if err != nil {
		return fmt.Errorf("FeedCreationError: %v", err)
	}
	fmt.Println(feed)

	// add the follow of the feed as well
	_, err = addFollow(user, feed, s)
	if err != nil {
		return fmt.Errorf("error creating follow of user and feed when adding the feed: %v", err)
	}

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("DBGetError: cannot get feeds from the database:\n%v", err)
	}

	for _, feed := range feeds {
		user, err := s.db.GetUserFromId(context.Background(), feed.UserID)
		if err != nil {
			return fmt.Errorf("DBGetError: cannot get creator of feed %s from the database:\n%v", feed.Name, err)
		}
		fmt.Printf("-\nName: %s\nURL: %s\nCreator: %s\n-\n", feed.Name, feed.Url, user.Name)
	}

	return nil
}
