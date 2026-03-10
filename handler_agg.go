package main

import (
	"context"
	"fmt"
	"time"
)

func handlerAggregate(s *state, cmd command) error {

	if len(cmd.arguments) <= 0 {
		return fmt.Errorf("mancano argomenti, serve intervallo di tempo es '30s'\n")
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
