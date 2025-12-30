package main

import (
	"context"
	"fmt"

	"github.com/ghis9917/database"
)

func handlerFollowing(s *State, cmd Command, user database.User) error {

	feedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	fmt.Printf("%s\n", user.Name)
	for _, ff := range feedFollows {
		fmt.Printf("\t* %s\n", ff.FeedName)
	}

	return nil
}
