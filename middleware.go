package main

import (
	"context"
	"fmt"

	"github.com/Wezax/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		userRecord, err := s.db.GetUser(context.Background(), s.config.CurrentUser)
		if err != nil {
			return fmt.Errorf("Couldn't get users from db: %v", err)
		}
		handler(s, cmd, userRecord)
		return nil
	}
}
