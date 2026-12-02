package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/embeque/bootdev-gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) > 1 {
		return fmt.Errorf("ArgumentError: 'browse' can have only 1 arg - limit (default: 2)")
	}
	var limit int = 2
	var err error
	if len(cmd.arguments) == 1 {
		limit, err = strconv.Atoi(cmd.arguments[0])
		if err != nil {
			return fmt.Errorf("StringConversionError: cannot convert limit argument to integer: %v", err)
		}
	}
	userpostparams := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	}
	userposts, err := s.db.GetPostsForUser(context.Background(), userpostparams)
	if err != nil {
		return fmt.Errorf("cannot get posts for the user: %v", err)
	}

	for _, post := range userposts {
		fmt.Println(post)
	}
	return nil
}
