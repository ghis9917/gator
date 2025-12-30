package main

import (
	"context"
	"fmt"
	"log"
)

func handlerLogin(s *State, cmd Command) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("Login hanler: Not enough or too many arguments given")
	}

	_, err := s.db.GetUserByName(context.Background(), cmd.args[0])
	if err != nil {
		log.Fatal("The user you tried to login as does not exist in the database.")
	}

	if err := s.cfg.SetUser(cmd.args[0]); err != nil {
		return fmt.Errorf("Login handler: %s", err)
	}

	fmt.Println("Login handler: user has been set.")

	return nil
}
