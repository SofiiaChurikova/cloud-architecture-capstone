package main

import (
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SofiiaChurikova/cloud-architecture-capstone/internal/metrics"
)

// Rights a token can have. "*" means all of them.
const (
	scopeRead   = "read"
	scopeWrite  = "write"
	scopeDelete = "delete"
	scopeAdmin  = "admin"
)

var knownScopes = map[string]bool{scopeRead: true, scopeWrite: true, scopeDelete: true, scopeAdmin: true, "*": true}

type apiToken struct {
	name       string
	secret     string
	scopes     map[string]bool
	maxDeletes int // 0 = no limit

	mu          sync.Mutex
	windowStart time.Time
	deletes     int
}

func (t *apiToken) can(scope string) bool {
	return t.scopes["*"] || t.scopes[scope]
}

// takeDelete counts one delete in the current window. It returns false and
// how long to wait when the token is over its limit.
func (t *apiToken) takeDelete(now time.Time, window time.Duration) (bool, time.Duration) {
	if t.maxDeletes == 0 {
		return true, 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if now.Sub(t.windowStart) >= window {
		t.windowStart = now
		t.deletes = 0
	}
	if t.deletes >= t.maxDeletes {
		return false, window - now.Sub(t.windowStart)
	}
	t.deletes++
	return true, 0
}

// parseTokens reads API_TOKENS: "name:token:scopes[:max_deletes];...".
// API_TOKEN (old, one token) is added as "default" with all rights.
func parseTokens(list, single string) ([]*apiToken, error) {
	var out []*apiToken
	names := map[string]bool{}
	for _, entry := range strings.Split(list, ";") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		parts := strings.Split(entry, ":")
		if len(parts) != 3 && len(parts) != 4 {
			return nil, fmt.Errorf("API_TOKENS entry %d: want name:token:scopes[:max_deletes]", len(out)+1)
		}
		name, secret := parts[0], parts[1]
		if name == "" || secret == "" {
			return nil, fmt.Errorf("API_TOKENS entry %d: empty name or token", len(out)+1)
		}
		if names[name] {
			return nil, fmt.Errorf("API_TOKENS: name %q is used twice", name)
		}
		names[name] = true
		t := &apiToken{name: name, secret: secret, scopes: map[string]bool{}}
		for _, sc := range strings.Split(parts[2], ",") {
			sc = strings.TrimSpace(sc)
			if !knownScopes[sc] {
				return nil, fmt.Errorf("API_TOKENS entry %q: unknown scope %q (use read, write, delete, admin or *)", name, sc)
			}
			t.scopes[sc] = true
		}
		if len(parts) == 4 {
			n, err := strconv.Atoi(parts[3])
			if err != nil || n < 1 {
				return nil, fmt.Errorf("API_TOKENS entry %q: max_deletes must be a number from 1", name)
			}
			t.maxDeletes = n
		}
		out = append(out, t)
	}
	if single != "" {
		if names["default"] {
			return nil, fmt.Errorf("API_TOKENS uses the name \"default\", which is taken by API_TOKEN")
		}
		out = append(out, &apiToken{name: "default", secret: single, scopes: map[string]bool{"*": true}})
	}
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[i].secret == out[j].secret {
				return nil, fmt.Errorf("tokens %q and %q are the same", out[i].name, out[j].name)
			}
		}
	}
	return out, nil
}

// findToken compares against every token in constant time, so the answer
// time doesn't tell how much of a token was right.
func (s *server) findToken(header string) *apiToken {
	var found *apiToken
	for _, t := range s.tokens {
		if subtle.ConstantTimeCompare([]byte(header), []byte("Bearer "+t.secret)) == 1 {
			found = t
		}
	}
	return found
}

// itemScope is the right an item request needs, by its method.
func itemScope(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead:
		return scopeRead
	case http.MethodDelete:
		return scopeDelete
	default:
		return scopeWrite
	}
}

func (s *server) auth(scope string, next http.HandlerFunc) http.Handler {
	return s.authBy(func(*http.Request) string { return scope }, next)
}

func (s *server) authBy(scopeOf func(*http.Request) string, next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(s.tokens) == 0 {
			next(w, r)
			return
		}
		deny := func(status int, client, msg string) {
			slog.Warn("request denied", "status", status, "client", client, "method", r.Method,
				"path", r.URL.Path, "trace_id", r.Header.Get(metrics.TraceHeader))
			http.Error(w, msg, status)
		}
		t := s.findToken(r.Header.Get("Authorization"))
		if t == nil {
			deny(http.StatusUnauthorized, "", "missing or wrong token")
			return
		}
		scope := scopeOf(r)
		if !t.can(scope) {
			deny(http.StatusForbidden, t.name, fmt.Sprintf("token %q has no %q right", t.name, scope))
			return
		}
		if scope == scopeDelete {
			if ok, wait := t.takeDelete(s.clock(), s.deleteWindow); !ok {
				w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
				deny(http.StatusTooManyRequests, t.name, fmt.Sprintf("token %q reached its limit of %d deletes per %s", t.name, t.maxDeletes, s.deleteWindow))
				return
			}
		}
		next(w, r)
	})
}
