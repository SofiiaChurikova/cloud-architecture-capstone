package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func doAs(t *testing.T, token, method, url, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp
}

func TestParseTokens(t *testing.T) {
	tokens, err := parseTokens("agent:a1:read,write,delete:5; autoscaler:b2:read,admin ;me:c3:*", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 3 || tokens[0].name != "agent" || tokens[0].maxDeletes != 5 || !tokens[2].can(scopeAdmin) {
		t.Fatalf("wrong tokens: %+v", tokens)
	}
	if tokens[0].can(scopeAdmin) || !tokens[1].can(scopeAdmin) || tokens[1].can(scopeDelete) {
		t.Fatal("wrong rights")
	}

	old, err := parseTokens("", "secret")
	if err != nil || len(old) != 1 || old[0].name != "default" || !old[0].can(scopeDelete) {
		t.Fatalf("API_TOKEN must be one token with all rights: %+v %v", old, err)
	}

	for _, bad := range []string{
		"agent:a1:read,drop", // unknown scope
		"agent:a1",           // no scopes
		"agent::read",        // empty token
		"agent:a1:read:0",    // limit must be >= 1
		"agent:a1:read:five", // limit must be a number
		"a:x:read;a:y:read",  // same name twice
		"a:x:read;b:x:write", // same token twice
	} {
		if _, err := parseTokens(bad, ""); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
}

func TestRightsPerRequest(t *testing.T) {
	srv := newServer()
	srv.tokens, _ = parseTokens("agent:ag:read,write,delete;reader:rd:read;ops:op:read,admin", "")
	c := httptest.NewServer(srv.routes())
	defer c.Close()

	expect(t, doAs(t, "", "GET", c.URL+"/tables", ""), http.StatusUnauthorized)
	expect(t, doAs(t, "wrong", "GET", c.URL+"/tables", ""), http.StatusUnauthorized)

	// Only admin creates tables.
	expect(t, doAs(t, "ag", "PUT", c.URL+"/tables/users", `{"partition_key":"id"}`), http.StatusForbidden)
	expect(t, doAs(t, "op", "PUT", c.URL+"/tables/users", `{"partition_key":"id"}`), http.StatusOK)

	// The agent writes, reads and deletes items.
	expect(t, doAs(t, "ag", "PUT", c.URL+"/tables/users/items/42", `{"name":"Ann"}`), http.StatusOK)
	expect(t, doAs(t, "ag", "GET", c.URL+"/tables/users/items/42", ""), http.StatusOK)

	// A read-only token can read, but not write or delete.
	expect(t, doAs(t, "rd", "GET", c.URL+"/tables/users/items/42", ""), http.StatusOK)
	expect(t, doAs(t, "rd", "HEAD", c.URL+"/tables/users/items/42", ""), http.StatusOK)
	expect(t, doAs(t, "rd", "PUT", c.URL+"/tables/users/items/43", `{"name":"Bob"}`), http.StatusForbidden)
	expect(t, doAs(t, "rd", "DELETE", c.URL+"/tables/users/items/42", ""), http.StatusForbidden)
	expect(t, doAs(t, "rd", "GET", c.URL+"/tables/users/items/42", ""), http.StatusOK)

	// /admin needs admin.
	expect(t, doAs(t, "ag", "GET", c.URL+"/admin/migration", ""), http.StatusForbidden)
	expect(t, doAs(t, "op", "GET", c.URL+"/admin/migration", ""), http.StatusOK)

	expect(t, doAs(t, "", "GET", c.URL+"/health", ""), http.StatusOK)
}

func TestDeleteLimitPerToken(t *testing.T) {
	srv := newServer()
	srv.tokens, _ = parseTokens("agent:ag:read,write,delete:2;me:mine:*", "")
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	srv.clock = func() time.Time { return now }
	c := httptest.NewServer(srv.routes())
	defer c.Close()

	expect(t, doAs(t, "mine", "PUT", c.URL+"/tables/users", `{"partition_key":"id"}`), http.StatusOK)
	for _, k := range []string{"1", "2", "3"} {
		expect(t, doAs(t, "mine", "PUT", c.URL+"/tables/users/items/"+k, `{"v":1}`), http.StatusOK)
	}

	expect(t, doAs(t, "ag", "DELETE", c.URL+"/tables/users/items/1", ""), http.StatusNoContent)
	expect(t, doAs(t, "ag", "DELETE", c.URL+"/tables/users/items/2", ""), http.StatusNoContent)
	third := doAs(t, "ag", "DELETE", c.URL+"/tables/users/items/3", "")
	expect(t, third, http.StatusTooManyRequests)
	if third.Header.Get("Retry-After") == "" {
		t.Fatal("429 without Retry-After")
	}
	expect(t, doAs(t, "ag", "GET", c.URL+"/tables/users/items/3", ""), http.StatusOK)

	// Another token has its own count, and no limit.
	expect(t, doAs(t, "mine", "DELETE", c.URL+"/tables/users/items/3", ""), http.StatusNoContent)

	// A new window gives the agent its deletes back.
	now = now.Add(time.Hour)
	expect(t, doAs(t, "mine", "PUT", c.URL+"/tables/users/items/3", `{"v":2}`), http.StatusOK)
	expect(t, doAs(t, "ag", "DELETE", c.URL+"/tables/users/items/3", ""), http.StatusNoContent)
}

func TestNoTokensMeansOpen(t *testing.T) {
	c := httptest.NewServer(newServer().routes())
	defer c.Close()
	expect(t, doAs(t, "", "PUT", c.URL+"/tables/users", `{"partition_key":"id"}`), http.StatusOK)
}
