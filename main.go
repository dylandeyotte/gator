package main

import (
	"fmt"
	"log"
	"os"

	"github.com/dylandeyotte/Aggregator/internal/config"
)

func main() {
	var s state

	// Read JSON file
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	// Assign JSON to state struct
	s.cfg = &cfg

	// Create commands map
	cmds := commands{
		make(map[string]func(*state, command) error),
	}

	// Register login command
	cmds.register("login", handlerLogin)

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
