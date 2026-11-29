package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/vitasukka/gator/internal/config"
	"github.com/vitasukka/gator/internal/database"

	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	var commandName string
	var args []string
	if len(os.Args) < 2 {
		fmt.Println("no enough arguments provided")
		os.Exit(1)
	} else if len(os.Args) == 2 {
		args = make([]string, 0)
	} else {
		args = os.Args[2:]
	}
	commandName = os.Args[1]
	cmd := command{name: commandName, args: args}

	cfg := config.Read()
	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		fmt.Printf("error trying to connect to pg: %v\n", err)
		os.Exit(1)
	}

	s := state{cfg: &cfg}
	s.db = database.New(db)

	c := commands{cmdList: make(map[string]func(s *state, cmd command) error)}
	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("reset", handlerReset)
	c.register("users", handlerUsers)
	c.register("agg", handlerAgg)
	c.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	c.register("feeds", handlerFeeds)
	c.register("follow", middlewareLoggedIn(handlerFollow))
	c.register("following", middlewareLoggedIn(handlerFollowing))
	c.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	c.register("browse", middlewareLoggedIn(handlerBrowse))

	err = c.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
