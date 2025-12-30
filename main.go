package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/ghis9917/config"
	"github.com/ghis9917/database"
	_ "github.com/lib/pq"
)

func main() {

	c, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("postgres", c.DbUrl)
	if err != nil {
		log.Fatal(err)
	}

	dbQueries := database.New(db)

	state := State{
		cfg: &c,
		db:  dbQueries,
	}

	commands := Commands{
		cmds: map[string]func(*State, Command) error{
			"login":     handlerLogin,
			"register":  handlerRegister,
			"reset":     handlerReset,
			"users":     handlerUsers,
			"agg":       handlerAggregate,
			"addfeed":   middlewareLoggedIn(handlerAddFeed),
			"feeds":     handlerFeeds,
			"follow":    middlewareLoggedIn(handlerFollow),
			"following": middlewareLoggedIn(handlerFollowing),
			"unfollow":  middlewareLoggedIn(handlerUnfollow),
			"browse":    handlerBrowse,
		},
	}

	args := os.Args
	if len(args) < 2 {
		log.Fatal("No command to run, terminating...")
	}

	cmd := Command{
		name: args[1],
		args: args[2:],
	}

	if err = commands.run(&state, cmd); err != nil {
		log.Fatal(err)
	}
}
