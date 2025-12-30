package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ghis9917/database"
	"github.com/google/uuid"
)

func handlerRegister(s *State, cmd Command) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("Register hanler: Not enough or too many arguments given")
	}

	_, err := s.db.GetUserByName(context.Background(), cmd.args[0])
	if err == nil {
		log.Fatal("User already exists")
	}

	now := time.Now()
	user, err := s.db.CreateUser(
		context.Background(),
		database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: now,
			UpdatedAt: now,
			Name:      cmd.args[0],
		},
	)
	if err != nil {
		return err
	}

	s.cfg.SetUser(user.Name)
	fmt.Println("User created successfully:")
	fmt.Printf("User ID: %v\n", user.ID)
	fmt.Printf("User CreatedAt: %v\n", user.CreatedAt)
	fmt.Printf("User UpdatedAt: %v\n", user.UpdatedAt)
	fmt.Printf("User Name: %v\n", user.Name)

	return nil
}
