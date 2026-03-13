package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/marintan01/gator/internal/database"
	"github.com/marintan01/gator/rss"
)

var dateFormats = []string{
	"Mon, 02 Jan 2006 15:04:05 -0700", // RFC1123Z più comune nei feed RSS
	"Mon, 02 Jan 2006 15:04:05 MST",
	"2006-01-02T15:04:05Z07:00", // RFC3339
}

func fetchFeed(ctx context.Context, feedURL string) (*rss.RSSFeed, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, http.NoBody)

	request.Header.Set("User-Agent", "gator")

	if err != nil {
		return &rss.RSSFeed{}, err
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return &rss.RSSFeed{}, err
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return &rss.RSSFeed{}, err
	}

	var rssFeed rss.RSSFeed
	err = xml.Unmarshal(body, &rssFeed)
	if err != nil {
		return &rss.RSSFeed{}, err
	}

	rssFeed.Channel.Title = html.UnescapeString(rssFeed.Channel.Title)
	rssFeed.Channel.Description = html.UnescapeString(rssFeed.Channel.Description)

	for index, item := range rssFeed.Channel.Item {
		rssFeed.Channel.Item[index].Description = html.UnescapeString(item.Description)
		rssFeed.Channel.Item[index].Link = html.UnescapeString(item.Link)
		rssFeed.Channel.Item[index].PubDate = html.UnescapeString(item.PubDate)
		rssFeed.Channel.Item[index].Title = html.UnescapeString(item.Title)
	}

	return &rssFeed, nil
}

func scrapeFeeds(ctx context.Context, s *state) error {

	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		return fmt.Errorf("ERROR(scrapeFeeds): %w", err)
	}

	err = s.db.MarkFeedFetched(
		context.Background(),
		database.MarkFeedFetchedParams{
			LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true},
			ID:            feed.ID,
		},
	)
	if err != nil {
		return fmt.Errorf("ERROR(scrapeFeeds): not able to mark feed as fetched %w", err)
	}

	rssFeed, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return fmt.Errorf("ERROR(scrapeFeeds): not able to fetchFeed - %w", err)
	}

	fmt.Printf("Gli item del link %s sono:\n", feed.Url)
	for _, item := range rssFeed.Channel.Item {

		fmt.Printf("Sto aggiungendo item rss Title: %s\n", item.Title)
		var parsedTime time.Time
		for _, parseType := range dateFormats {
			parsedTime, err = time.Parse(parseType, item.PubDate)

			if err == nil {
				break
			}
		}

		if err != nil {
			fmt.Printf("ERROR(scrapeFeeds): not able to convert date %+v\n", err)
			continue
		}

		_, err := s.db.AddPost(
			ctx,
			database.AddPostParams{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Title:     item.Title,
				Url:       item.Link,
				Description: sql.NullString{
					String: item.Description,
					Valid:  item.Description != "",
				},
				PublishedAt: parsedTime,
				FeedID:      feed.ID,
			},
		)

		if err != nil {
			fmt.Printf("ERROR(scrapeFeeds): was not able to add the post %+v\n", err)
			continue
		}
		fmt.Printf("Aggiunto item %s\n", item.Title)
		time.Sleep(time.Duration(2))
	}
	return nil
}
