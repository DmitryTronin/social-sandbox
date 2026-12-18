package main

import "fmt"

type author struct {
	Name, Handle, AvatarURL string
}

type tweet struct {
	ID, Text, CreatedAt      string
	Author                   author
	Likes, Retweets, Replies int
	LikedByMe, RetweetedByMe bool
}

// Each page can switch between the two labels without mutating the shared feed.
type reaction struct {
	Pressed          bool
	Label, Alternate string
}

func newReaction(label, alternate string, count int, pressed bool) reaction {
	delta := 1
	if pressed {
		label, alternate = alternate, label
		delta = -1
	}
	return reaction{
		Pressed:   pressed,
		Label:     fmt.Sprintf("%s (%d)", label, count),
		Alternate: fmt.Sprintf("%s (%d)", alternate, count+delta),
	}
}

func (t tweet) Like() reaction {
	return newReaction("Like", "Liked", t.Likes, t.LikedByMe)
}

func (t tweet) Retweet() reaction {
	return newReaction("Retweet", "Retweeted", t.Retweets, t.RetweetedByMe)
}

var sampleTweets = []tweet{
	{
		ID:        "1",
		Text:      "Hello world! This is a sample tweet.",
		Author:    author{"John Doe", "johndoe", "/avatars/avatar-1.svg"},
		CreatedAt: "2024-01-15T10:30:00Z",
		Likes:     42, Retweets: 10, Replies: 5,
	},
	{
		ID:        "2",
		Text:      "Just shipped a new feature! Feeling great about the team effort.",
		Author:    author{"Jane Smith", "janesmith", "/avatars/avatar-2.svg"},
		CreatedAt: "2024-01-15T11:00:00Z",
		Likes:     128, Retweets: 34, Replies: 12,
	},
	{
		ID:        "3",
		Text:      "React + TypeScript is such a powerful combo. Love the type safety!",
		Author:    author{"Alex Chen", "alexcodes", "/avatars/avatar-3.svg"},
		CreatedAt: "2024-01-15T12:15:00Z",
		Likes:     89, Retweets: 21, Replies: 7,
	},
	{
		ID:        "4",
		Text:      "Hot take: tabs > spaces. Fight me.",
		Author:    author{"Sam Rivera", "samdev", "/avatars/avatar-4.svg"},
		CreatedAt: "2024-01-15T13:45:00Z",
		Likes:     256, Retweets: 67, Replies: 43,
	},
	{
		ID:        "5",
		Text:      "Morning coffee + code review = perfect start to the day.",
		Author:    author{"Morgan Lee", "morganlee", "/avatars/avatar-5.svg"},
		CreatedAt: "2024-01-16T08:00:00Z",
		Likes:     73, Retweets: 8, Replies: 3,
	},
}
