package main

import (
	"context"
	"fmt"
	"time"

	"github.com/embeque/bootdev-gator/internal/database"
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
		return follow, fmt.Errorf("error in creating follow from feed and user: %v\n", err)
	}
	return follow, nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("ArgumentError: 'follow' requires only one argument - (url of feed)\n")
	}
	url := cmd.arguments[0]

	// user, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
	// if err != nil {
	// 	return fmt.Errorf("cannot get user to follow feed: %v", err)
	// }
	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("cannot get feed to follow: %v\n", err)
	}

	_, err = addFollow(user, feed, s)
	if err != nil {
		return fmt.Errorf("error in creating follow from feed and user: %v\n", err)
	}

	fmt.Printf("username: %s, feedname: %s\n", user.Name, feed.Name)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	// user, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
	// if err != nil {
	// 	return fmt.Errorf("cannot get user for following: %v", err)
	// }

	followings, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("cannot get the following for the given user: %v\n", err)
	}

	for _, follow := range followings {
		fmt.Printf("- %s", follow.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("ArgumentError: 'unfollow' required only 1 argument - (url of feed)\n")
	}
	url := cmd.arguments[0]

	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("cannot get feed to unfollow: %v\n", err)
	}

	delfollowparams := database.DeleteFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	err = s.db.DeleteFollow(context.Background(), delfollowparams)
	if err != nil {
		return fmt.Errorf("cannot delete follow: %v\n", err)
	}

	return nil
}
