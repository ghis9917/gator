package main

import (
	"context"
	"fmt"
)

func handlerFeeds(s *State, cmd Command) error {

	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, f := range feeds {

		user, err := s.db.GetUserByID(context.Background(), f.UserID)
		if err != nil {
			return err
		}

		fmt.Printf("* %s\t%s\t%s\n", f.Name, f.Url, user.Name)
	}

	return nil
}
