package main

import (
	"context"
	"fmt"
	"time"

	"github.com/embeque/bootdev-gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("ArgumentError: 'agg' require only one arg - timestring\n")
	}
	timestring := cmd.arguments[0]
	duration, err := time.ParseDuration((timestring))
	if err != nil {
		return fmt.Errorf("Invalid timestring entered use 1h /m/s: %v\n", err)
	}
	fmt.Printf("Collecting feeds every %s\n", timestring)

	c := time.Tick(duration)
	for _ = range c {
		scrapeFeeds(s)
	}

	// url := "https://www.wagslane.dev/index.xml"
	// feed, err := fetchFeed(context.Background(), url)
	// if err != nil {
	// return fmt.Errorf("FetchingError: cannot fetch feed due to:\n%v", err)
	// }
	// fmt.Println(feed)
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) < 2 {
		return fmt.Errorf("ArgumentError: 'addfeed' needs two arguments only - name - url\n")
	}

	name, url := cmd.arguments[0], cmd.arguments[1]

	// user, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
	// if err != nil {
	// 	return fmt.Errorf("GetUserError: %v", err)
	// }

	// _, err = fetchFeed(context.Background(), url)

	feedparams := database.CreateFeedParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	}
	feed, err := s.db.CreateFeed(context.Background(), feedparams)
	if err != nil {
		return fmt.Errorf("FeedCreationError: %v\n", err)
	}
	fmt.Println(feed)

	// add the follow of the feed as well
	_, err = addFollow(user, feed, s)
	if err != nil {
		return fmt.Errorf("error creating follow of user and feed when adding the feed: %v\n", err)
	}

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("DBGetError: cannot get feeds from the database:\n%v\n", err)
	}

	for _, feed := range feeds {
		user, err := s.db.GetUserFromId(context.Background(), feed.UserID)
		if err != nil {
			return fmt.Errorf("DBGetError: cannot get creator of feed %s from the database:\n%v\n", feed.Name, err)
		}
		fmt.Printf("-\nName: %s\nURL: %s\nCreator: %s\n-\n", feed.Name, feed.Url, user.Name)
	}

	return nil
}
