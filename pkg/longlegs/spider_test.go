package longlegs

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewSpiderRobotsBlocked(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			fmt.Fprint(w, "User-agent: *\nDisallow: /\n")
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	spider, err := NewSpider("route285.com/0", server.URL, 0, 0)

	assert.Nil(t, spider)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "robots.txt")
	}
}

func TestNewSpiderRobotsAllowed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	spider, err := NewSpider("route285.com/0", server.URL, 0, 0)

	assert.NoError(t, err)
	assert.NotNil(t, spider)
}

func TestNewSpiderInvalidURL(t *testing.T) {
	spider, err := NewSpider("route285.com/0", "://not-a-url", 0, 0)

	assert.Nil(t, spider)
	assert.Error(t, err)
}
