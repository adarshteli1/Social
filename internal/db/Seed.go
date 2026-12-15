package db

import (
	"Social/internal/store"
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/rand"
)

func Seed(store store.Storage, db *sql.DB) {
	ctx := context.Background()

	users := generateusers(50)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Println("error starting transaction", err)
		return
	}

	for _, user := range users {
		if err := store.Users.Create(ctx, tx, user); err != nil {
			_ = tx.Rollback()
			log.Println("errors creating users", err)
			return
		}
	}

	// new: save the users before creating posts
	if err := tx.Commit(); err != nil {
		log.Println("error committing users", err)
		return
	}
	posts := generateposts(100, users)
	for _, post := range posts {
		if err := store.Posts.Create(ctx, post); err != nil {
			log.Println("errors creating posts", err)
			return
		}
	}

	comments := generatecomments(250, users, posts)
	for _, comment := range comments {
		if err := store.Comments.Create(ctx, comment); err != nil {
			log.Println("errors creating comment", err)
			return
		}
	}

	log.Println("Seeding Complete")

}

func generateusers(num int) []*store.User {
	users := make([]*store.User, num)

	for i := 0; i < num; i++ {
		user := &store.User{
			Username: usernames[i%len(usernames)] + fmt.Sprintf("%d", i),
			Email:    usernames[i%len(usernames)] + fmt.Sprintf("%d", i) + "@example.com",
			Role: store.Roles{
				Name: "user",
			},
		}
		if err := user.Password.Set("123123"); err != nil {
			panic(err)
		}
		users[i] = user

	}
	return users
}

func generateposts(num int, users []*store.User) []*store.Post {
	posts := make([]*store.Post, num)
	for i := 0; i < num; i++ {
		user := users[rand.Intn(len(users))]

		posts[i] = &store.Post{
			UserId:  user.UserID,
			Title:   titles[rand.Intn(len(titles))],
			Content: contents[rand.Intn(len(contents))],
			Tags: []string{
				tags[rand.Intn(len(tags))],
				tags[rand.Intn(len(tags))],
			},
		}
	}
	return posts
}

func generatecomments(num int, users []*store.User, posts []*store.Post) []*store.Comments {
	cms := make([]*store.Comments, num)

	for i := 0; i < num; i++ {
		cms[i] = &store.Comments{
			PostId:  posts[rand.Intn(len(posts))].PostID,
			UserId:  users[rand.Intn(len(users))].UserID,
			Content: comments[rand.Intn(len(comments))],
		}
	}
	return cms
}

// usernames,titles,contents,tags
var usernames = []string{
	"alice", "bob", "charlie", "dave", "eve", "frank", "grace", "heidi", "ivan", "judy",
	"mallory", "oscar", "peggy", "sybil", "trent", "victor", "walter", "wendy", "xavier", "yvonne",
	"zack", "aarav", "aditya", "ananya", "arjun", "diya", "isha", "kabir", "kavya", "meera",
	"neha", "nikhil", "pranav", "priya", "rahul", "riya", "rohan", "saanvi", "siddharth", "tanya",
	"varun", "vikram", "zoya", "liam", "noah", "oliver", "elijah", "james", "william", "benjamin",
}

var titles = []string{
	"Building a REST API in Go from Scratch",
	"Understanding Go Concurrency with Goroutines",
	"Why PostgreSQL Is My Favorite Database",
	"Mastering Middleware Patterns in Chi Router",
	"Optimistic Locking Explained Simply",
	"Clean Architecture in Go Backend Projects",
	"Dockerizing Your Go Microservices",
	"Handling Database Migrations Safely",
	"Context Timeouts and Cancellation in Go",
	"Debugging Common SQL Mistakes",
	"A Beginner's Guide to JWT Authentication",
	"Structuring Repositories in Go",
	"How Connection Pooling Speeds Up Queries",
	"Writing Effective Table-Driven Tests",
	"REST vs GraphQL: When to Use Which",
	"Deploying Go Apps on Linux Servers",
	"Preventing Race Conditions in Production",
	"Designing Scalable Social Feeds",
	"Tips for Cleaner Git Commit Histories",
	"Lessons Learned Building My First Backend",
}

var contents = []string{
	"Starting with standard net/http and chi makes building fast, idiomatic REST APIs in Go straightforward without heavy framework overhead.",
	"Goroutines and channels let you handle thousands of concurrent tasks easily, as long as you synchronize shared state properly.",
	"PostgreSQL brings rock-solid ACID guarantees, array columns, and great indexing options that scale cleanly as your app grows.",
	"Wrapping routes with custom middleware keeps authentication, logging, and request context injection completely separated from handler logic.",
	"Using a version column in your UPDATE WHERE clause prevents two simultaneous edits from silently overwriting each other.",
	"Separating transport handlers from storage interfaces makes your codebase easier to read, test, and swap databases later.",
	"Multi-stage Docker builds let you compile a static Go binary into a tiny image that deploys in seconds.",
	"Versioned SQL migrations keep your local, staging, and production database schemas completely in sync.",
	"Always pass request-scoped contexts with timeouts to database queries so slow queries never hang your server.",
	"Checking trailing commas, parameter placeholders, and foreign key constraints saves hours when troubleshooting SQL errors.",
	"Stateless authentication with signed tokens lets your API verify user identity on every request without session storage.",
	"Grouping database queries by domain inside a central Storage struct keeps CRUD operations predictable across the whole project.",
	"Tuning max open and idle database connections prevents PostgreSQL from getting overwhelmed under sudden traffic spikes.",
	"Table-driven tests in Go let you run dozens of edge cases through a single clean test function.",
	"REST works great for predictable resource endpoints, while GraphQL shines when clients need flexible nested queries.",
	"Running your compiled Go binary behind a reverse proxy with systemd keeps your API resilient in production.",
	"Testing concurrent requests early with goroutines and WaitGroups exposes subtle race conditions before users ever hit them.",
	"Using LEFT JOINs and pagination keeps feed queries fast even when posts accumulate thousands of comments.",
	"Small, focused commits with clear prefixes make tracking down bugs and reviewing history effortless.",
	"Building an API from scratch teaches you how routing, middleware, SQL, and error handling fit together under the hood.",
}
var tags = []string{
	"golang",
	"backend",
	"postgresql",
	"rest-api",
	"concurrency",
	"chi-router",
	"sql",
	"docker",
	"microservices",
	"clean-architecture",
	"migrations",
	"jwt",
	"authentication",
	"database",
	"testing",
	"linux",
	"devops",
	"system-design",
	"git",
	"webdev",
}
var comments = []string{
	"Great explanation! That cleared up how optimistic locking works in practice.",
	"Clean and easy to follow. Appreciate the practical Go examples.",
	"I ran into that exact foreign key error yesterday—wish I had read this sooner!",
	"Using context timeouts for every DB query saved us from cascading failures in prod.",
	"Nice breakdown of Chi middleware patterns. Keeping handlers slim makes testing so much easier.",
	"PostgreSQL array columns are underrated for storing simple tags without extra join tables.",
	"Thanks for sharing! How would you handle pagination when the feed grows large?",
	"Solid architecture tips. Separating the store layer keeps everything super maintainable.",
	"Testing race conditions with goroutines and WaitGroup is a must-do before shipping.",
	"Bookmarking this for when I set up database migrations on my next project.",
	"Totally agree on keeping commits small and focused—makes debugging with git bisect a breeze.",
	"Pointer fields for partial PATCH updates is such a clean idiomatic Go trick.",
	"Looking forward to the next post on wiring up JWT authentication!",
	"Really helpful walkthrough. The SQL query examples are spot on.",
	"Connection pooling tuning made a massive difference in our API response times.",
	"Simple, direct, and straight to the point. Best kind of backend tutorial.",
	"Never thought about wrapping all API responses in a consistent JSON envelope—great idea.",
	"This helped me fix a subtle bug in my update handler. Thank you!",
	"Awesome write-up! Always enjoy reading real-world Go backend lessons.",
	"Straightforward and production-ready approach. Keep these coming!",
}
