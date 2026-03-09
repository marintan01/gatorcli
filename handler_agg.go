package main

import (
	"context"
)

func handlerAggregate(s *state, cmd command) error {

	rssFeed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}

	rssFeed.Print()

	return nil
}
