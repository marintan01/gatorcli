package rss

import "fmt"

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (rss RSSFeed) Print() {
	fmt.Printf("Title: %s\n", rss.Channel.Title)
	fmt.Printf("Link: %s\n", rss.Channel.Link)
	fmt.Printf("Description: %s\n", rss.Channel.Description)

	for _, item := range rss.Channel.Item {

		fmt.Printf("Title: %s\n", item.Title)
		fmt.Printf("Link: %s\n", item.Link)
		fmt.Printf("Description: %s\n", item.Description)
		fmt.Printf("PubDate: %s\n", item.PubDate)

	}
}
