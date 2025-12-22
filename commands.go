package main

import (
	"errors"
	"fmt"

	"github.com/dylandeyotte/Aggregator/internal/config"
)

type state struct {
	cfg *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	cmd map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	// Check if command exists
	runCmd, ok := c.cmd[cmd.name]
	if !ok {
		return errors.New("Unknown command")
	}
	// Run command
	return runCmd(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmd[name] = f
}

func handlerLogin(s *state, cmd command) error {
	// Check if args is empty
	if len(cmd.args) == 0 {
		return errors.New("No arguments found")
	}
	// Set user to config
	err := s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	// Print if ok
	fmt.Println(cmd.args[0], "is set to go")
	return nil
}
