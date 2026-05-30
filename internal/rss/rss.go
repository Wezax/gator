package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"time"
)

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

func FetchFeed(ctx context.Context, feedUrl string) (*RSSFeed, error) {
	httpRequest, err := http.NewRequestWithContext(ctx, "GET", feedUrl, nil)
	if err != nil {
		return &RSSFeed{}, fmt.Errorf("Couldn't create requests: %v", err)
	}
	httpRequest.Header.Set("User-Agent", "gator")
	httpClient := http.Client{
		Timeout: 60*time.Second,
	}
	res, err := httpClient.Do(httpRequest)
	if err != nil {
		return &RSSFeed{}, fmt.Errorf("Sending request failed: %v", err)
	}
	if res.StatusCode != 200 {
		return &RSSFeed{}, fmt.Errorf("Request came back with error code: %d", res.StatusCode)
	}
	defer res.Body.Close()
	var rssDto RSSFeed
	readBody, err := io.ReadAll(res.Body)
	if err != nil {
		return &RSSFeed{}, fmt.Errorf("Can't read body: %v", err)
	}
	err = xml.Unmarshal(readBody, &rssDto)
	if err != nil {
		return &RSSFeed{}, fmt.Errorf("Can't map request to DTO: %v", err)
	}
	decodeHtmlInRssFeed(&rssDto)
	return &rssDto, nil
}

func decodeHtmlInRssFeed(rss *RSSFeed){
	rss.Channel.Title = html.UnescapeString(rss.Channel.Title)
	rss.Channel.Description = html.UnescapeString(rss.Channel.Description)
	for i := 0; i<len(rss.Channel.Item); i++ {
		rss.Channel.Item[i].Title = html.UnescapeString(rss.Channel.Item[i].Title)
		rss.Channel.Item[i].Description = html.UnescapeString(rss.Channel.Item[i].Description)
	}
}
