package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/vitasukka/gator/internal/database"

	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if cmd.args == nil || len(cmd.args) == 0 {
		return fmt.Errorf("username is required")
	}

	userName := cmd.args[0]
	_, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(userName)
	if err != nil {
		return err
	}
	fmt.Printf("user has been set to: %s\n", userName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if cmd.args == nil || len(cmd.args) == 0 {
		return fmt.Errorf("no username provided")
	}

	userName := cmd.args[0]
	userParams := database.CreateUserParams{Name: userName, CreatedAt: time.Now(), UpdatedAt: time.Now(), ID: uuid.New()}

	_, err := s.db.GetUser(context.Background(), userName)
	if err == nil {
		return fmt.Errorf("user already exists")
	}

	user, err := s.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return err
	}
	fmt.Println(user)
	return nil
}

func handlerReset(s *state, cmd command) error {
	return s.db.DeleteUsers(context.Background())
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	current := s.cfg.CurrentUserName

	for _, user := range users {
		if user.Name == current {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

func handlerAgg(s *state, cmd command) error {
	if cmd.args == nil || len(cmd.args) < 1 {
		return fmt.Errorf("no time between reqs provided")
	}

	timeBetweenReqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %v\n", timeBetweenReqs)
	ticker := time.NewTicker(timeBetweenReqs)

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}

}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if cmd.args == nil || len(cmd.args) < 2 {
		return fmt.Errorf("not enough arguments provided")
	}
	name := cmd.args[0]
	url := cmd.args[1]

	feedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		Name:      name,
		Url:       url,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID}

	_, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return err
	}

	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ID_2:      user.ID,
		ID_3:      feedParams.ID,
	}

	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return err
	}

	return err
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		user, err := s.db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			return err
		}
		fmt.Println(feed.Name)
		fmt.Println(feed.Url)
		fmt.Println(user.Name)
	}

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if cmd.args == nil || len(cmd.args) < 1 {
		return fmt.Errorf("no arguments provided")
	}

	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return err
	}

	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ID_2:      user.ID,
		ID_3:      feed.ID,
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return err
	}

	fmt.Println(feedFollow.FeedName)
	fmt.Println(feedFollow.UserName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	followedFeeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, feed := range followedFeeds {
		fmt.Println(feed.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if cmd.args == nil || len(cmd.args) < 1 {
		return fmt.Errorf("no url provided")
	}

	url := cmd.args[0]
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return err
	}

	deleteParams := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	_, err = s.db.DeleteFeedFollow(context.Background(), deleteParams)

	return err
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	var limit int32
	if cmd.args == nil || len(cmd.args) == 0 {
		limit = 2
	} else {
		c, err := strconv.ParseInt(cmd.args[0], 10, 32)
		if err != nil {
			limit = 2
		} else {
			limit = int32(c)
		}
	}

	postForUserParams := database.GetPostsForUserParams{
		ID:    user.ID,
		Limit: limit,
	}
	posts, err := s.db.GetPostsForUser(context.Background(), postForUserParams)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println(post)
	}

	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}

}
