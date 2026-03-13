package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/marintan01/gator/internal/database"
)

func handlerAggregate(s *state, cmd command) error {

	if len(cmd.arguments) < 1 {
		return fmt.Errorf("usage: %s <timestamp>", cmd.Name)
	}
	inputDuration := cmd.arguments[0]
	timeBetweenRequests, err := time.ParseDuration(inputDuration)
	if err != nil {
		return fmt.Errorf("ERROR(handlerAggregate): non sono riuscito a fare il parsing della durata %w", err)
	}

	fmt.Printf("Collecting feeds every %v\n", timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(context.Background(), s)
	}
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	var limit = int32(2)
	if len(cmd.arguments) == 1 {
		parsed, err := strconv.Atoi(cmd.arguments[0])
		if err != nil {
			return fmt.Errorf("ERROR(handlerBrowse): limite non valido: %w", err)
		}
		limit = int32(parsed)
	}

	fmt.Printf("Sto facendo la query per %s", user.ID)
	posts, err := s.db.GetPostsFromUser(
		context.Background(),
		database.GetPostsFromUserParams{
			UserID: user.ID,
			Limit:  limit,
		},
	)

	if err != nil {
		return fmt.Errorf("ERROR(handlerBrowse): errore nella raccolta dei posts %w", err)
	}

	fmt.Printf("Trovati %d posts più recenti dei feed che segui sono:\n", len(posts))
	for _, post := range posts {
		fmt.Printf("- %s - %s \n", post.Title, post.Description.String)
	}

	return nil
}
