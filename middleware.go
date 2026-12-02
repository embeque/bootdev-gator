package main

import (
	"context"
	"fmt"
	"os"

	"github.com/embeque/bootdev-gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
		if err != nil {
			fmt.Printf("CustomError: No User Logged In, exiting and try again ..\n")
			os.Exit(1)
		}
		return handler(s, cmd, user)
	}
}
