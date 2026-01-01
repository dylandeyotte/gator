package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/dylandeyotte/Aggregator/internal/config"
	"github.com/dylandeyotte/Aggregator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	// Set browsing limit
	limit := 2
	if len(cmd.args) == 1 {
		if parsed, err := strconv.Atoi(cmd.args[0]); err == nil {
			limit = parsed
		}

	}
	// Grab posts
	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}
	// Print posts
	for _, post := range posts {
		fmt.Println("Title:", post.Title)
		fmt.Println("URL:", post.Url)
		fmt.Println("Published at:", post.PublishedAt)
		fmt.Println("Description:", post.Description)
		fmt.Println("---------------------")
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("not enough arguments")
	}
	url := cmd.args[0]
	// Find feed
	feed, err := s.db.FeedsByURL(context.Background(), url)
	if err != nil {
		return err
	}
	// Unfollow
	if err := s.db.Unfollow(context.Background(), database.UnfollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}); err != nil {
		return err
	}
	// Print results
	fmt.Printf("%v unfollowed", feed.Name)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	// Create feed follows
	ff, err := s.db.GetFeedFollowsForUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}
	// Check if no feeds
	if len(ff) == 0 {
		fmt.Println("no feeds followed")
	}
	// Print all follows
	for _, feed := range ff {
		fmt.Println(feed.FeedName)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("not enough arguments")
	}
	// Get feed
	feed, err := s.db.FeedsByURL(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	// Create feed follows
	ff, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return err
	}
	// Print names
	fmt.Printf("Name: %v\nFeed: %v\n", ff.UserName, ff.FeedName)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	// Get feeds
	feedRows, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	// Check length
	if len(feedRows) == 0 {
		fmt.Println("No feeds found")
		return nil
	}
	// Print feeds
	for _, row := range feedRows {
		fmt.Println(row)
	}

	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	// Check arg length
	if len(cmd.args) != 2 {
		return errors.New("not enough arguments")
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
	if err != nil {
		return err
	}
	// Create feed follow
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    newFeed.ID,
	})
	if err != nil {
		return err
	}
	// Print results
	fmt.Println(newFeed)

	return nil
}

func handlerAgg(s *state, cmd command) error {
	// Check arg length
	if len(cmd.args) != 1 {
		return fmt.Errorf("invalid argument amount")
	}
	// Find and set time interval
	timeBetweenRequests := cmd.args[0]
	timeBetweenReqs, err := time.ParseDuration(timeBetweenRequests)
	if err != nil {
		return err
	}
	fmt.Printf("Collecting feeds every %v", timeBetweenReqs)

	// Run the time interval
	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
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
