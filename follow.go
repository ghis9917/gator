package main

import (
	"context"
	"fmt"
	"time"

	"github.com/ghis9917/database"
	"github.com/google/uuid"
)

func handlerFollow(s *State, cmd Command, user database.User) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("Follow handler: Not enough or too many arguments given")
	}

	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return err
	}

	now := time.Now()
	feedFollow, err := s.db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: now,
			UpdatedAt: now,
			FeedID:    feed.ID,
			UserID:    user.ID,
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("%s => now follows => %s\n", feedFollow.UserName, feedFollow.FeedName)

	return nil
}
