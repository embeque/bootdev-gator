package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/embeque/bootdev-gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("ArgumentError: login handler expects only one argument - username\n")
	}
	username := cmd.arguments[0]
	_, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return fmt.Errorf("UserAccessError: %v", err)
	}
	if err := s.config.SetUser(username); err != nil {
		return err
	}
	fmt.Printf("\"%s\" has been set to current user.\n", username)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("ArgumentError: login handler expects only one argument - username\n")
	}
	username := cmd.arguments[0]
	userParams := database.CreateUserParams{
		ID:        uuid.New(),
		Name:      username,
		UpdatedAt: time.Now(),
		CreatedAt: time.Now(),
	}
	user, err := s.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return err
	}
	if err = s.config.SetUser(username); err != nil {
		return err
	}
	fmt.Printf("%s is set to current user with id: %v", user.Name, user.ID)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("RecordDeletionError: cannot delete users from the table: %v\n", err)
	}
	fmt.Println("All the records from the 'users' table has been deleted.")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		text := fmt.Sprintf("* %s", user.Name)
		if user.Name == s.config.CurrentUserName {
			text = fmt.Sprintf("%s (current)", text)
		}
		fmt.Println(text)
	}
	return nil
}
