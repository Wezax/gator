package main

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/Wezax/gator/internal/database"
	"github.com/Wezax/gator/internal/rss"
	"github.com/google/uuid"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("Usage: agg <time_between_reqs>")
	}
	duration, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("Couldn't parse duration: %v", err)
	}
	fmt.Printf("Collecting feeds every: %s\n", duration)
	ticker := time.NewTicker(duration)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
}

func scrapeFeeds(s *state) error {
	feedToFetch, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("Couldn't get feed to fetch: %v", err)
	}
	err = s.db.MarkFeedAsFetchedById(context.Background(), database.MarkFeedAsFetchedByIdParams{
		UpdatedAt: time.Now().UTC(),
		LastFetchedAt: sql.NullTime{
			Time:  time.Now().UTC(),
			Valid: true,
		},
		ID: feedToFetch.ID,
	})
	if err != nil {
		return fmt.Errorf("Couldn't mark feed as fetched: %v", err)
	}
	feedList, err := rss.FetchFeed(context.Background(), feedToFetch.Url)
	if err != nil {
		return err
	}
	fmt.Printf("Fetched from %s\n", feedToFetch.Url)
	for _, item := range feedList.Channel.Item {
		parsedTime, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			parsedTime = time.Now().UTC()
		}
		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			PublishedAt: parsedTime,
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{
				String: item.Description,
				Valid:  true,
			},
			FeedID: feedToFetch.ID,
		})
		if err != nil {
			fmt.Printf("Couldn't create post: %v, continuing...\n", err)
			continue
		}
		fmt.Printf("Post: %s was saved\n", item.Title)
	}
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error{
	recordLimit := 2
	var err error
	if len(cmd.args) > 0 {
		recordLimit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("Usage: browse [optional]<int_post_limit>")
		}
	}
	feedPostData, err := s.db.GetPostsByUserId(context.Background(), database.GetPostsByUserIdParams{
		UserID: user.ID,
		Limit: int32(recordLimit),
	})
	if err != nil {
		return fmt.Errorf("Couldn't get posts to browse: %v", err)
	}
	fmt.Printf("User's posts:\n")
	for _, item := range feedPostData{
		fmt.Printf("  - %s\n", item.Title)
		fmt.Printf("  %s\n", item.Url)
	}
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	FeedRecords, err := s.db.GetFeedsWithUserName(context.Background())
	if err != nil {
		return fmt.Errorf("Couldn't get feeds from db: %v", err)
	}
	fmt.Printf("Feeds list:\n")
	for _, feed := range FeedRecords {
		fmt.Printf("  - Name: %s, URL: %s, Created by: %s\n", feed.Name, feed.Url, feed.UserName)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("Usage: follow <feed_url>")
	}
	url := cmd.args[0]
	feedRecord, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Coudln't retrieve feed by given url: %v", err)
	}
	insertedFeedRecord, err := s.db.InsertFeedFollow(context.Background(), database.InsertFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feedRecord.ID,
	})
	fmt.Printf("Feed %s subscribed by %s\n", insertedFeedRecord.FeedName, insertedFeedRecord.UserName)
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("Usage: unfollow <feed_url>")
	}
	url := cmd.args[0]
	feedRecord, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Coudln't retrieve feed by given url: %v", err)
	}
	err = s.db.RemoveFeedFollowByUserIdAndFeedURL(context.Background(), database.RemoveFeedFollowByUserIdAndFeedURLParams{
		UserID: user.ID,
		Url:    feedRecord.Url,
	})
	if err != nil {
		return fmt.Errorf("Coudln't unsubscribe from given link: %v", err)
	}
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	userFeedRecords, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("Couldn't get followed feeds for user: %v", err)
	}
	fmt.Printf("User %s is following:\n", s.config.CurrentUser)
	for _, feedFollow := range userFeedRecords {
		fmt.Printf("  - %s\n", feedFollow.FeedName)
	}
	return nil

}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("Usage: addfeed <feed_name> <feed_url>")
	}
	name := cmd.args[0]
	url := cmd.args[1]
	feedRecord, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("Couldn't create feed record: %v", err)
	}
	_, err = s.db.InsertFeedFollow(context.Background(), database.InsertFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		FeedID:    feedRecord.ID,
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("Couldn't create feed follow record: %v", err)
	}
	fmt.Printf("Feed created: %+v\n", feedRecord)
	return nil
}
