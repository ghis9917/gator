package main

import (
	"context"
	"fmt"
	"strconv"
)

func handlerBrowse(s *State, cmd Command) error {

	if len(cmd.args) > 1 {
		return fmt.Errorf("Aggregate hanler: Not enough or too many arguments given")
	}

	var limit int
	if len(cmd.args) == 1 {
		l, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
		limit = l
	} else {
		limit = 2
	}

	posts, err := s.db.GetPosts(context.Background(), int32(limit))
	if err != nil {
		return err
	}

	for _, p := range posts {

		fmt.Printf("* %s\t%s\t%s\n", p.Title, p.Url, p.Description.String)

	}

	return nil
}
