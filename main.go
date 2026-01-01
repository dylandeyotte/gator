package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"

	"github.com/dylandeyotte/Aggregator/internal/config"
	"github.com/dylandeyotte/Aggregator/internal/database"
)

func main() {
	var s state

	// Read JSON file
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	// Open connection to postgres
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	dbQueries := database.New(db)

	// Set up state struct
	s.cfg = &cfg
	s.db = dbQueries

	// Create commands map
	cmds := commands{
		make(map[string]func(*state, command) error),
	}

	// Register commands
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("reset", handlerReset)

	// Check if enough arguments
	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments")
		os.Exit(1)
	}

	// Set command name and arguments
	c := command{
		name: os.Args[1],
		args: os.Args[2:],
	}

	// Run command
	if err := cmds.run(&s, c); err != nil {
		log.Fatal(err)
	}

}
