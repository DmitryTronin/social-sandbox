package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestViewer(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("unexpected response: %d %v", rec.Code, rec.Header())
	}

	body := rec.Body.String()
	if n := strings.Count(body, "<article "); n != 5 {
		t.Fatalf("got %d tweets, want 5", n)
	}
	for _, want := range []string{
		"<h1>Tweet Viewer</h1>",
		`src="/avatars/avatar-1.svg" alt="John Doe"`,
		"@johndoe",
		"Hello world! This is a sample tweet.",
		"Reply (5)",
		`aria-pressed="false" data-alternate="Retweeted (11)">Retweet (10)</button>`,
		`aria-pressed="false" data-alternate="Liked (43)">Like (42)</button>`,
		`aria-pressed="false" data-alternate="Liked (129)">Like (128)</button>`,
		"Hot take: tabs &gt; spaces. Fight me.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in viewer", want)
		}
	}
}

func TestAvatars(t *testing.T) {
	h := handler()
	for _, tweet := range sampleTweets {
		path := tweet.Author.AvatarURL
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/svg+xml" ||
			!strings.Contains(rec.Body.String(), "<svg") {
			t.Errorf("expected SVG at %s, got %d %v", path, rec.Code, rec.Header())
		}
	}
}

func TestUnknownPaths(t *testing.T) {
	h := handler()
	for _, path := range []string{"/missing", "/avatars/missing.svg", "/avatars/"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s returned %d, want 404", path, rec.Code)
		}
	}
}

func TestReactionLabels(t *testing.T) {
	initial := tweet{Likes: 42, Retweets: 10}
	active := tweet{Likes: 43, Retweets: 11, LikedByMe: true, RetweetedByMe: true}
	for _, tt := range []struct {
		got, want reaction
	}{
		{initial.Like(), reaction{false, "Like (42)", "Liked (43)"}},
		{active.Like(), reaction{true, "Liked (43)", "Like (42)"}},
		{initial.Retweet(), reaction{false, "Retweet (10)", "Retweeted (11)"}},
		{active.Retweet(), reaction{true, "Retweeted (11)", "Retweet (10)"}},
	} {
		if tt.got != tt.want {
			t.Errorf("got %+v, want %+v", tt.got, tt.want)
		}
	}
}
