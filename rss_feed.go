package main

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"

	"github.com/marintan01/gator/rss"
)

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
