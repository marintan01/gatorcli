package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/marintan01/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {

	if len(cmd.arguments) < 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.Name)
	}
	name := cmd.arguments[0]
	url := cmd.arguments[1]

	feed, err := s.db.AddFeed(
		context.Background(),
		database.AddFeedParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      name,
			Url:       url,
			UserID:    user.ID,
		},
	)

	if err != nil {
		log.Fatal("ERROR(handlerAddFeed): ", err)
		os.Exit(1)
	}

	fmt.Printf("add feed:\n%+v\n", feed)

	cmd.arguments = []string{url}
	err = handlerFollow(s, cmd, user)
	if err != nil {
		return err
	}
	return nil

}

func handlerFeeds(s *state, cmd command, user database.User) error {
	feeds, err := s.db.Feeds(context.Background())
	if err != nil {
		return err
	}

	errorList := []error{}
	for _, feed := range feeds {
		fmt.Println("feed:")
		fmt.Println(feed.Name)
		fmt.Println(feed.Url)
		if err != nil {
			fmt.Println(feed.UserID)
			errorList = append(errorList, fmt.Errorf("ERROR(handlerFeeds): user not matched %w", err))
			continue
		}
		fmt.Println(user.Name)
	}

	return errors.Join(errorList...)
}
