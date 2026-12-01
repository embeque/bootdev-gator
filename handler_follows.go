package main

import (
	"context"
	"fmt"
	"time"

	"github.com/embeque/gator/internal/database"
)

func addFollow(user database.User, feed database.Feed, s *state) (follow []database.CreateFeedFollowRow, err error) {
	follow_params := database.CreateFeedFollowParams{
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	follow, err = s.db.CreateFeedFollow(context.Background(), follow_params)
	if err != nil {
		return follow, fmt.Errorf("error in creating follow from feed and user: %v", err)
	}
	return follow, nil
}

func handlerFollow(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("ArgumentError: 'follow' requires only one argument - (url of feed)")
	}
	url := cmd.arguments[0]

	user, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
	if err != nil {
		return fmt.Errorf("cannot get user to follow feed: %v", err)
	}
	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("cannot get feed to follow: %v", err)
	}

	_, err = addFollow(user, feed, s)
	if err != nil {
		return fmt.Errorf("error in creating follow from feed and user: %v", err)
	}

	fmt.Printf("username: %s, feedname: %s", user.Name, feed.Name)

	return nil
}

func handlerFollowing(s *state, cmd command) error {
	user, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
	if err != nil {
		return fmt.Errorf("cannot get user for following: %v", err)
	}

	followings, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("cannot get the following for the given user: %v", err)
	}

	for _, follow := range followings {
		fmt.Printf("- %s", follow.FeedName)
	}

	return nil
}
