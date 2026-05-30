package main

import (
	"fmt"

	"github.com/Wezax/gator/internal/config"
	"github.com/Wezax/gator/internal/database"
)

type state struct {
	config *config.Config
	db *database.Queries
}

type command struct {
	name string
	args []string
}
type commands struct {
	commandMap map[string]func(*state, command) error
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commandMap[name] = f
}

func (c *commands) run(s *state, cmd command) error {
	commandFunc, ok := c.commandMap[cmd.name]
	if !ok {
		return fmt.Errorf("No command like: %s\n", cmd.name)
	}
	err := commandFunc(s, cmd)
	if err != nil {
		return err
	}
	return nil
}
