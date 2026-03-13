package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/marintan01/gator/internal/database"
)

func handlerReset(s *state, cmd command) error {

	err := s.db.ResetUsers(context.Background())
	if err != nil {
		log.Fatal("ERROR: ", err)
		os.Exit(1)
	}

	fmt.Printf("INFO: users Table wiped out nice one")
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	userName := cmd.arguments[0]

	user, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		log.Fatal("ERROR: ", err)
		os.Exit(1)
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return err
	}

	fmt.Println("The user has been set:")
	printUser(user)

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) < 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	userName := cmd.arguments[0]
	user, err := s.db.CreateUser(
		context.Background(),
		database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      userName,
		},
	)

	if err != nil {
		log.Fatal("ERROR(handlerRegister): ", err)
		os.Exit(1)
	}

	s.cfg.SetUser(user.Name)

	fmt.Println("The user has been added to the database:")
	printUser(user)

	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	users, err := s.db.Getusers(context.Background())
	if err != nil {
		return fmt.Errorf("could not list the users %w", err)
	}

	fmt.Println("The currect users are:")
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
			continue
		}
		fmt.Printf("* %s\n", user.Name)
	}

	fmt.Printf("INFO: users Table wiped out nice one")
	return nil
}

func printUser(user database.User) {
	fmt.Printf(" * ID:      %v\n", user.ID)
	fmt.Printf(" * Name:    %v\n", user.Name)
}
