package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/dylandeyotte/Aggregator/internal/config"
	"github.com/dylandeyotte/Aggregator/internal/database"
)

type state struct {
	db  *database.Queries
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

func handlerGetUsers(s *state, cmd command) error {
	// Get list of users
	userList, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	// Print users
	for _, user := range userList {
		if s.cfg.CurrentUserName == user.Name {
			fmt.Println("*", user.Name, "(current)")
		} else {
			fmt.Println("*", user.Name)
		}
	}
	return nil
}

func handlerReset(s *state, cmd command) error {
	// Check length of arguments
	if len(cmd.args) > 1 {
		return errors.New("Too many arguments")
	}
	// Clear table
	if err := s.db.ClearTable(context.Background()); err != nil {
		return err
	}
	// Print results
	fmt.Println("Reset of table successful")
	os.Exit(0)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	// Check if name is provided
	if len(cmd.args) == 0 {
		return errors.New("No name provided")
	}
	// Create user
	newUser, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	// Write user to JSON file
	s.cfg.CurrentUserName = cmd.args[0]
	if err := config.Write(*s.cfg); err != nil {
		return err
	}
	// Print results
	fmt.Printf("%v successfully created", s.cfg.CurrentUserName)
	fmt.Printf("%+v\n", newUser)

	return nil

}

func handlerLogin(s *state, cmd command) error {
	// Check if args is empty
	if len(cmd.args) == 0 {
		return errors.New("No arguments found")
	}
	// Check if user exists
	name, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	if name != cmd.args[0] {
		fmt.Println("User does not exist")
		os.Exit(1)
	}
	// Set user to config
	err = s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	// Write user to JSON file
	if err := config.Write(*s.cfg); err != nil {
		return err
	}
	// Print if ok
	fmt.Println(cmd.args[0], "is set to go")
	return nil
}
