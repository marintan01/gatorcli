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

func handlerAddFeed(s *state, cmd command) error {

	if len(cmd.arguments) <= 1 {
		return fmt.Errorf("mancano gli argomenti")
	}
	name := cmd.arguments[0]
	url := cmd.arguments[1]
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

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
	err = handlerFollow(s, cmd)
	if err != nil {
		return err
	}
	return nil

}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.Feeds(context.Background())
	if err != nil {
		return err
	}

	errorList := []error{}
	for _, feed := range feeds {
		fmt.Println("feed:")
		fmt.Println(feed.Name)
		fmt.Println(feed.Url)
		user, err := s.db.GetUserById(context.Background(), feed.UserID)
		if err != nil {
			fmt.Println(feed.UserID)
			errorList = append(errorList, fmt.Errorf("ERROR(handlerFeeds): user not matched %w", err))
			continue
		}
		fmt.Println(user.Name)
	}

	return errors.Join(errorList...)
}
