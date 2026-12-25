package feed_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/thePiyushPriyadarshi/ripple/internal/feed"
	"github.com/thePiyushPriyadarshi/ripple/internal/platform/testdb"
	"github.com/thePiyushPriyadarshi/ripple/internal/posts"
	"github.com/thePiyushPriyadarshi/ripple/internal/timeline"
	"github.com/thePiyushPriyadarshi/ripple/internal/users"
)

type client struct {
	t   *testing.T
	url string
	rdb *redis.Client
}

func newClient(t *testing.T) *client {

	db, rdb := testdb.New(t), testdb.Redis(t)
	tl := timeline.New(db, rdb, 2)
	u, p, f := users.New(db, tl), posts.New(db, tl), feed.New(db, tl)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", u.Create)
	mux.HandleFunc("POST /posts", u.Auth(p.Create))
	mux.HandleFunc("POST /users/{handle}/follow", u.Auth(u.Follow))
	mux.HandleFunc("GET /feed", u.Auth(f.List))

	srv := httptest.NewServer(mux)

	t.Cleanup(srv.Close)

	return &client{t: t, url: srv.URL}
}

func (c *client) call(method, path, token, body string, want int, out any) {

	c.t.Helper()

	req, err := http.NewRequest(method, c.url+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)

	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != want {
		c.t.Fatalf("%s %s: status = %d, want %d", method, path, res.StatusCode, want)
	}

	if out == nil {
		return
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
}

// signUp creates a user and return their token.
func (c *client) signUp(handle string) string {
	c.t.Helper()
	var out struct {
		Token string `json:"token"`
	}
	c.call("POST", "/users", "", fmt.Sprintf(`{"handle":%q}`, handle), http.StatusCreated, &out)
	return out.Token
}

func TestFeedPaging(t *testing.T) {
	c := newClient(t)
	alice, bob, carol := c.signUp("alice"), c.signUp("bob"), c.signUp("carol")

	c.call("POST", "/users/alice/follow", carol, "", http.StatusNoContent, nil)
	c.call("POST", "/users/bob/follow", carol, "", http.StatusNoContent, nil)

	for i, token := range []string{alice, bob, alice, bob, carol} {
		c.call("POST", "/posts", token, fmt.Sprintf(`{"body" : "post %d"}`, i+1), http.StatusCreated, nil)
	}

	var got []int64
	path := "/feed?limit=2"

	for {
		var page feed.Page
		c.call("GET", path, carol, "", http.StatusOK, &page)
		for _, p := range page.Posts {
			got = append(got, p.ID)
		}

		if page.NextCursor == nil {
			break
		}
		path = fmt.Sprintf("/feed?limit=2&cursor=%d", *page.NextCursor)

		c.call("POST", "/posts", bob, `{"body": "while you are reading"}`, http.StatusCreated, nil)
	}

	if want := []int64{4, 3, 2, 1}; !slices.Equal(got, want) {
		t.Fatalf("feed ids = %v, want %v", got, want)
	}

}
