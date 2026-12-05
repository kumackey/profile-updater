package adapter

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/kumackey/profile-updater/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestRSSClient_FetchItems(t *testing.T) {
	tests := map[string]struct {
		rssURL    *url.URL
		wantCount int
	}{
		"kumackeyは8記事以上書いていること": {
			mustURL("https://zenn.dev/kumackey/feed"), 8,
		},
		"はてなブログのフィードが取得できること": {
			mustURL("https://staff.hatenablog.com/rss"), 1,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			c := RSSClient{&http.Client{}}
			items, err := c.FetchItems(context.Background(), test.rssURL)
			assert.Nil(t, err)
			assert.GreaterOrEqual(t, len(items), test.wantCount)
		})
	}
}

func TestParsePubDate(t *testing.T) {
	want := time.Date(2026, 11, 27, 1, 22, 23, 0, time.UTC)

	for _, v := range []string{"Fri, 27 Nov 2026 01:22:23 GMT", "Fri, 27 Nov 2026 10:22:23 +0900"} {
		got, err := parsePubDate(v)
		assert.Nil(t, err)
		assert.True(t, want.Equal(got), v)
	}
}

func mustURL(v string) *url.URL {
	u, err := url.Parse(v)
	if err != nil {
		panic(err)
	}
	return u
}

func TestRSSClient_FetchItems_Failed(t *testing.T) {
	tests := map[string]struct {
		rssURL *url.URL
	}{
		"適当なユーザ名ではフィードが発見できないこと": {
			mustURL("https://zenn.dev/invalidinvalidusersampletest/feed"),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			c := RSSClient{&http.Client{}}
			_, err := c.FetchItems(context.Background(), test.rssURL)
			assert.Equal(t, domain.ErrRssNotFound, err)
		})
	}
}
