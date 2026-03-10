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

func handlerFollow(s *state, cmd command, user database.User) error {

	if len(cmd.arguments) <= 0 {
		return fmt.Errorf("mancano gli argomenti")
	}
	url := cmd.arguments[0]
	feed, err := s.db.GetFeedsByUrl(context.Background(), url)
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

func handlerFollowing(s *state, cmd command, user database.User) error {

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

func handlerUnfollow(s *state, cmd command, user database.User) error {

	if len(cmd.arguments) <= 0 {
		return fmt.Errorf("manca una argomento, devi inserire url del feed da unfolloware")
	}
	feed_url := cmd.arguments[0]

	feed, err := s.db.GetFeedsByUrl(context.Background(), feed_url)
	if err != nil {
		log.Fatal("ERROR(handlerUnfollow)) feed non trovato: ", err)
		os.Exit(1)
	}

	err = s.db.UnfollowFeedForUser(
		context.Background(),
		database.UnfollowFeedForUserParams{
			UserID: user.ID,
			FeedID: feed.ID,
		},
	)

	if err != nil {
		log.Fatal("ERROR(handlerUnfollow)): ", err)
		os.Exit(1)
	}

	fmt.Printf("Hey %s hi unfollowato %s complimenti!\n", user.Name, feed.Name)
	return nil

}
