package main

import (
	"context"
	"fmt"

	"github.com/ghis9917/database"
)

func handlerUnfollow(s *State, cmd Command, user database.User) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("Follow handler: Not enough or too many arguments given")
	}

	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return err
	}

	if err = s.db.DeleteFeedFollow(
		context.Background(),
		database.DeleteFeedFollowParams{
			FeedID: feed.ID,
			UserID: user.ID,
		},
	); err != nil {
		return err
	}

	return nil
}
