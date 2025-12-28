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

func handlerFeeds(s *state, cmd command) error {
	feedRows, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	if len(feedRows) == 0 {
		fmt.Println("No feeds found")
		return nil
	}

	for _, row := range feedRows {
		fmt.Println(row)
	}

	return nil
}

func handlerAddFeed(s *state, cmd command) error {
	// Check arg length
	if len(cmd.args) < 2 {
		return errors.New("not enough arguments")
	}
	// Retrieve user
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}
	// Create Feed
	newFeed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
	})
	// Print results
	fmt.Println(newFeed)

	return nil
}

func handlerAgg(s *state, cmd command) error {
	ctx := context.Background()

	feed, err := fetchFeed(ctx, "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}

	fmt.Printf("Feed: %+v\n", feed)
	return nil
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
	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	if user.Name != cmd.args[0] {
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
