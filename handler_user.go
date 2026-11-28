package main

import "fmt"

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("ArgumentError: login handler expects only one argument - username")
	}
	username := cmd.arguments[0]
	if err := s.config.SetUser(username); err != nil {
		return err
	}
	fmt.Printf("\"%s\" has been set to current user.\n", username)
	return nil
}
