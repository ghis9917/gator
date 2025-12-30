package main

import (
	"context"

	"github.com/ghis9917/database"
)

func middlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {

	return func(s *State, cmd Command) error {

		user, err := s.db.GetUserByName(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}

		if err = handler(s, cmd, user); err != nil {
			return err
		}

		return nil
	}

}
