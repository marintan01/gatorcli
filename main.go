package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/marintan01/gator/internal/config"
	"github.com/marintan01/gator/internal/database"
	"github.com/marintan01/gator/internal/rssapi"
)

type state struct {
	db     *database.Queries
	cfg    *config.Config
	client *rssapi.Client
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("%v", err)
	}

	db, err := sql.Open("postgres", cfg.DBURL)
	dbQueries := database.New(db)

	currentState := state{
		dbQueries,
		&cfg,
		&rssapi.Client{},
	}

	myCommands := commands{
		commandMap: make(map[string]func(*state, command) error),
	}

	// Command list
	myCommands.register("login", handlerLogin)
	myCommands.register("register", handlerRegister)
	myCommands.register("reset", handlerReset)
	myCommands.register("users", handlerGetUsers)
	myCommands.register("agg", handlerAggregate)
	myCommands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	myCommands.register("feeds", middlewareLoggedIn(handlerFeeds))
	myCommands.register("follow", middlewareLoggedIn(handlerFollow))
	myCommands.register("following", middlewareLoggedIn(handlerFollowing))
	myCommands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	myCommands.register("browse", middlewareLoggedIn(handlerBrowse))
	// END command list

	if len(os.Args) < 2 {
		fmt.Println("Needs more arguments")
		os.Exit(1)
	}

	programmName := os.Args[1]
	inputList := os.Args[2:]
	err = myCommands.run(&currentState, command{programmName, inputList})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}
