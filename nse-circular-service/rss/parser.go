package rss

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"nse-circular-service/models"

	"github.com/mmcdole/gofeed"
)

const RSSFeedURL = "https://nsearchives.nseindia.com/content/RSS/Circulars.xml"

// Parser handles fetching and parsing the RSS feed
type Parser struct {
	fp *gofeed.Parser
}

// NewParser creates a new RSS parser instance
func NewParser() *Parser {
	return &Parser{
		fp: gofeed.NewParser(),
	}
}

// FetchCirculars retrieves items from the NSE RSS feed and converts them to internal models
func (p *Parser) FetchCirculars(ctx context.Context) ([]models.Circular, error) {
	log.Printf("Fetching RSS feed from: %s", RSSFeedURL)

	feed, err := p.fp.ParseURLWithContext(RSSFeedURL, ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to parse RSS feed: %w", err)
	}

	var circulars []models.Circular
	for _, item := range feed.Items {
		pubDate := time.Now() // Default to now if parsing fails
		if item.PublishedParsed != nil {
			pubDate = *item.PublishedParsed
		}

		if strings.HasSuffix(strings.ToLower(item.Link), ".zip") {
			continue
		}

		circulars = append(circulars, models.Circular{
			Title:       item.Title,
			Link:        item.Link,
			Description: item.Description,
			PubDate:     pubDate,
		})
	}

	log.Printf("Successfully fetched %d circulars", len(circulars))
	return circulars, nil
}
