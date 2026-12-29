package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const sessionStory = `
initial: hall
memory:
  integers:
    count: {initial: 0, min: 0, max: 100}
  labels: {stats: {count: Count}}
states:
  hall:
    title: Hall
    text: "Count is {count}."
    events:
      add: {text: Add, target: hall, set: {count: "count + 1"}}
      leave: {text: Leave, target: yard}
  yard: {title: Yard, events: {}}
`

func testServer(t *testing.T, story string) *server {
	t.Helper()
	path := filepath.Join(t.TempDir(), "story.yaml")
	if err := os.WriteFile(path, []byte(story), 0600); err != nil {
		t.Fatal(err)
	}
	handler, err := newHandler(path)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func request(handler http.Handler, cookie *http.Cookie, method, path, event string) *httptest.ResponseRecorder {
	form := url.Values{}
	if event != "" {
		form.Set("choice", event)
	}
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return w
}

func startPlayer(t *testing.T, handler http.Handler) *http.Cookie {
	t.Helper()
	w := request(handler, nil, http.MethodGet, "/", "")
	cookies := w.Result().Cookies()
	if w.Code != http.StatusOK || len(cookies) != 1 || cookies[0].Value == "" ||
		!cookies[0].HttpOnly || cookies[0].Path != "/" || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("unexpected initial response: %d, cookies: %v", w.Code, cookies)
	}
	return cookies[0]
}

func TestIndependentPlaythroughs(t *testing.T) {
	handler := testServer(t, sessionStory)
	a := startPlayer(t, handler)
	b := startPlayer(t, handler)
	if body := request(handler, a, "GET", "/", "").Body.String(); strings.Contains(body, `<details id="inventory"`) {
		t.Fatal("unexpected inventory section for an adventure without inventory labels")
	}

	check := func(player *http.Cookie, method, path, event, want string) {
		t.Helper()
		w := request(handler, player, method, path, event)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s %s: want %q, got %d %s", method, path, want, w.Code, w.Body)
		}
	}
	check(a, "POST", "/choose", "add", "Count is 1.")
	check(a, "GET", "/", "", "Count is 1.")
	check(b, "GET", "/", "", "Count is 0.")
	check(a, "POST", "/choose", "leave", "<h1>Yard</h1>")
	check(b, "GET", "/map", "", `"titles":["Hall"]`)
	check(b, "POST", "/choose", "add", "Count is 1.")

	updated := strings.Replace(sessionStory, "title: Hall", "title: Lobby", 1)
	if err := os.WriteFile(handler.adventureFile, []byte(updated), 0600); err != nil {
		t.Fatal(err)
	}
	check(b, "POST", "/restart", "", "Count is 0.")
	check(b, "GET", "/map", "", `"titles":["Lobby"]`)
	check(a, "GET", "/", "", "<h1>Yard</h1>")
	check(a, "GET", "/map", "", `"titles":["Hall","Yard"]`)

	if err := os.WriteFile(handler.adventureFile, []byte("initial: missing"), 0600); err != nil {
		t.Fatal(err)
	}
	if w := request(handler, a, "POST", "/restart", ""); w.Code != http.StatusInternalServerError {
		t.Fatalf("restart with an invalid adventure returned %d", w.Code)
	}
	check(a, "GET", "/", "", "<h1>Yard</h1>")
	check(a, "GET", "/map", "", `"titles":["Hall","Yard"]`)
}

func TestConcurrentSessionStartsAndRestarts(t *testing.T) {
	handler := testServer(t, `
initial: idle
states:
  idle:
    title: Idle
    events:
      start: {text: Start, once: true, call: {proc: step}}
procs:
  step:
    title: Active
    return_guard: "false"
    events: {wait: {text: Wait}}
`)
	for _, name := range []string{"first", "second"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			player := startPlayer(t, handler)
			for range 2 {
				w := request(handler, player, http.MethodPost, "/choose", "start")
				if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<h1>Active</h1>") {
					t.Fatalf("enter procedure: %d %s", w.Code, w.Body)
				}
				w = request(handler, player, http.MethodPost, "/restart", "")
				if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<h1>Idle</h1>") {
					t.Fatalf("restart: %d %s", w.Code, w.Body)
				}
			}
		})
	}
}

func TestInventoryHidesOnlyNoneAndZero(t *testing.T) {
	handler := testServer(t, `
initial: idle
memory:
  strings:
    tool: {initial: none, values: [none, held]}
  integers:
    count: {initial: 0, min: 0, max: 2}
  labels:
    stats: {count: Count}
    inventory: {count: Supplies, tool: Tool}
states:
  idle:
    title: Idle
    events:
      collect: {target: idle, set: {count: "1", tool: "'held'"}}
`)
	player := startPlayer(t, handler)
	before := request(handler, player, "GET", "/", "").Body.String()
	stats, inventory, found := strings.Cut(before, `<details id="inventory">`)
	if !found || !strings.Contains(inventory, "Your pack is empty.") ||
		!strings.Contains(stats, "<dt>Count:</dt>") || !strings.Contains(stats, "<dd>0</dd>") ||
		strings.Contains(before, "Supplies:") || strings.Contains(before, "Tool:") {
		t.Fatalf("expected a zero-valued stat and empty inventory: %s", before)
	}
	after := request(handler, player, "POST", "/choose", "collect").Body.String()
	stats, inventory, found = strings.Cut(after, `<details id="inventory">`)
	items, _, closed := strings.Cut(inventory, "</details>")
	if !found || !closed || !strings.Contains(stats, "<dt>Count:</dt>") || strings.Contains(items, "Your pack is empty.") ||
		!strings.Contains(items, "<dt>Supplies:</dt>") || !strings.Contains(items, "<dt>Tool:</dt>") {
		t.Fatalf("expected both items inside the inventory and stats outside it: %s", after)
	}
}

func TestSessionExpiry(t *testing.T) {
	handler := testServer(t, sessionStory)
	active := startPlayer(t, handler)
	idle := startPlayer(t, handler)
	now := time.Now()
	handler.sessions[active.Value].lastSeen = now.Add(-time.Hour)
	handler.sessions[idle.Value].lastSeen = now.Add(-time.Hour)
	request(handler, active, http.MethodGet, "/map", "")
	handler.expireSessions(now.Add(sessionTimeout - time.Hour))
	if len(handler.sessions) != 1 || handler.sessions[active.Value] == nil {
		t.Fatal("cleanup should remove only the idle session")
	}

	handler.sessions[active.Value].lastSeen = now.Add(-sessionTimeout)
	w := request(handler, active, http.MethodPost, "/choose", "add")
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value == active.Value || !strings.Contains(w.Body.String(), "Count is 0.") {
		t.Fatalf("expired choice should start a fresh game without applying the event: %s", w.Body)
	}
	if w := request(handler, active, http.MethodGet, "/map", ""); w.Code != http.StatusGone {
		t.Fatalf("expired map status = %d, want 410", w.Code)
	}
}

func TestConcurrentChoicesInOneSession(t *testing.T) {
	handler := testServer(t, sessionStory)
	player := startPlayer(t, handler)
	var group sync.WaitGroup
	for range 10 {
		group.Go(func() {
			request(handler, player, http.MethodPost, "/choose", "add")
		})
	}
	group.Wait()
	w := request(handler, player, http.MethodGet, "/", "")
	if !strings.Contains(w.Body.String(), "Count is 10.") {
		t.Fatalf("concurrent turns lost progress: %s", w.Body)
	}
}
