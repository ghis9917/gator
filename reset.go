package main

import "context"

func handlerReset(s *State, cmd Command) error {

	if err := s.db.DeleteAllUsers(context.Background()); err != nil {
		return err
	}

	return nil
}
