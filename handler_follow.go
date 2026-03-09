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

func handlerFollow(s *state, cmd command) error {

	if len(cmd.arguments) <= 0 {
		return fmt.Errorf("mancano gli argomenti")
	}
	url := cmd.arguments[0]
	feed, err := s.db.GetFeedsByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	fmt.Printf("lui vuole aggiungere %s, questo %s", s.cfg.CurrentUserName, feed.Name)
	feedFollow, err := s.db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    user.ID,
			FeedID:    feed.ID,
		},
	)

	if err != nil {
		log.Fatal("ERROR(handlerAddFollow): ", err)
		os.Exit(1)
	}

	fmt.Printf("add feedFollow:\n%+v\n", feedFollow)
	return nil

}

func handlerFollowing(s *state, cmd command) error {

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	following, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)

	if err != nil {
		log.Fatal("ERROR(handlerAddFeed): ", err)
		os.Exit(1)
	}

	for _, follow := range following {
		fmt.Printf("following:\n%+v\n", follow)
	}
	return nil

}
