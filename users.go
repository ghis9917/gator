package main

import (
	"context"
	"fmt"
)

func handlerUsers(s *State, cmd Command) error {

	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return err
	}

	for _, u := range users {
		line := fmt.Sprintf("* %s", u.Name)
		if u.Name == s.cfg.CurrentUserName {
			line += " (current)"
		}
		line = fmt.Sprintf("%s\n", line)
		fmt.Printf("%s", line)
	}

	return nil
}
