package main

import (
	"context"
	"fmt"
	"time"

	"github.com/ghis9917/database"
	"github.com/google/uuid"
)

func handlerAddFeed(s *State, cmd Command, user database.User) error {

	if len(cmd.args) != 2 {
		return fmt.Errorf("Add Feed handler: Not enough or too many arguments given")
	}

	now := time.Now()
	feed, err := s.db.CreateFeed(
		context.Background(),
		database.CreateFeedParams{
			ID:        uuid.New(),
			CreatedAt: now,
			UpdatedAt: now,
			Name:      cmd.args[0],
			Url:       cmd.args[1],
			UserID:    user.ID,
		},
	)
	if err != nil {
		return err
	}

	_, err = s.db.CreateFeedFollow(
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

	fmt.Println("Feed created successfully:")
	fmt.Printf("Feed ID: %v\n", feed.ID)
	fmt.Printf("Feed CreatedAt: %v\n", feed.CreatedAt)
	fmt.Printf("Feed UpdatedAt: %v\n", feed.UpdatedAt)
	fmt.Printf("Feed Name: %v\n", feed.Name)
	fmt.Printf("Feed URL: %v\n", feed.Url)
	fmt.Printf("Feed UserID: %v\n", feed.UserID)

	return nil
}
