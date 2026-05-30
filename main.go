package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/Wezax/gator/internal/config"
	"github.com/Wezax/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	configObj, err := config.Read()
	if err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}
	db, err := sql.Open("postgres", configObj.DbUrl)
	if err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}
	dbQueries := database.New(db)
	stateObj := state{
		config: &configObj,
		db:     dbQueries,
	}
	commandsObj := commands{
		commandMap: map[string]func(*state, command) error{},
	}
	commandsObj.register("login", handlerLogin)
	commandsObj.register("register", handlerRegister)
	commandsObj.register("reset", handlerReset)
	commandsObj.register("users", handlerUsers)
	commandsObj.register("agg", handlerAgg)
	commandsObj.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commandsObj.register("feeds", handlerFeeds)
	commandsObj.register("follow", middlewareLoggedIn(handlerFollow))
	commandsObj.register("following", middlewareLoggedIn(handlerFollowing))
	commandsObj.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commandsObj.register("browse", middlewareLoggedIn(handlerBrowse))
	args := os.Args
	if len(args) < 2 {
		fmt.Printf("No arguments given\n")
		os.Exit(1)
	}
	cmdName := args[1]
	cmdArgs := args[2:]
	err = commandsObj.run(&stateObj, command{name: cmdName, args: cmdArgs})
	if err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}
}
