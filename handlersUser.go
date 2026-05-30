package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Wezax/gator/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) <= 0 {
		return errors.New("Usage: login <username>")
	}
	userName := cmd.args[0]
	_, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		return fmt.Errorf("User: %s does not exists!", userName)
	}
	err = s.config.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("User %s has been set\n", cmd.args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) <= 0 {
		return errors.New("Usage: register <username>")
	}
	userName := cmd.args[0]
	userRecord, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      userName,
	})
	if err != nil {
		return fmt.Errorf("Couldn't create user: %v", err)
	}
	err = s.config.SetUser(userName)
	if err != nil {
		return fmt.Errorf("Couldn't set current user: %v", err)
	}
	fmt.Printf("User was created: %s, %s, %s, %s\n", userRecord.ID, userRecord.Name, userRecord.CreatedAt, userRecord.UpdatedAt)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUser(context.Background())
	if err != nil {
		return fmt.Errorf("Couldn't create user: %v", err)
	}
	fmt.Print("Users deleted\n")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	userRecords, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Couldn't get users from db: %v", err)
	}
	currentUser := s.config.CurrentUser
	for _, user := range userRecords{
		if user.Name == currentUser{
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

