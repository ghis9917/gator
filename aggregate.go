package main

import (
	"context"
	"database/sql"
	"fmt"
	"html"
	"time"

	"github.com/ghis9917/database"
	"github.com/google/uuid"
)

func handlerAggregate(s *State, cmd Command) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("Aggregate hanler: Not enough or too many arguments given")
	}

	time_between_reqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %s\n", time_between_reqs.String())

	ticker := time.NewTicker(time_between_reqs)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return err
		}
	}

}

func scrapeFeeds(s *State) error {

	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	now := time.Now()
	if err = s.db.MarkFeedFetched(
		context.Background(),
		database.MarkFeedFetchedParams{
			LastFetchedAt: sql.NullTime{
				Time:  now,
				Valid: true,
			},
			ID: feed.ID,
		},
	); err != nil {
		return err
	}

	feedContent, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	for _, post := range feedContent.Channel.Item {
		publishedAt, err := time.Parse(time.RFC1123, post.PubDate)
		if err != nil {
			return err
		}
		nullableDescription := sql.NullString{
			String: html.UnescapeString(post.Description),
			Valid:  true,
		}
		_, err = s.db.CreatePost(
			context.Background(),
			database.CreatePostParams{
				ID:          uuid.New(),
				CreatedAt:   now,
				UpdatedAt:   now,
				Title:       html.UnescapeString(post.Title),
				Url:         post.Link,
				Description: nullableDescription,
				PublishedAt: publishedAt,
				FeedID:      feed.ID,
			},
		)
		if err != nil {
			continue
		}

	}

	return nil

}
