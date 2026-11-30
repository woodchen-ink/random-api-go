package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"random-api-go/config"
)

func TestSessionRoundTrip(t *testing.T) {
	a := NewAuth(&config.Config{BaseURL: "https://x.test", OAuthClientID: "id", OAuthClientSecret: "secret"})
	tok := a.Issue(&SessionUser{ID: 7, Username: "wood"})
	if u := a.Verify(tok); u == nil || u.ID != 7 {
		t.Fatalf("verify failed: %v", u)
	}
	if a.Verify(tok[:3]+"x"+tok[3:]) != nil || a.Verify("garbage") != nil {
		t.Fatal("tampered token accepted")
	}
	u, _ := a.AuthorizeURL("st")
	if !strings.Contains(u, "redirect_uri=https%3A%2F%2Fx.test%2Fapi%2Fadmin%2Foauth%2Fcallback") {
		t.Fatalf("bad authorize url: %s", u)
	}
}

func TestNormalizeURL(t *testing.T) {
	if u, err := NormalizeURL(" /pic/all/ "); err != nil || u != "pic/all" {
		t.Fatalf("got %q %v", u, err)
	}
	for _, bad := range []string{"api/x", "Admin", "a b", "a/../b", "", "robots.txt"} {
		if _, err := NormalizeURL(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestApplyRules(t *testing.T) {
	own := []Rule{{From: "a.com", To: "b.com"}}
	global := []Rule{{From: "b.com", To: "c.com"}}
	if got := applyRules("https://a.com/x", own, global); got != "https://c.com/x" {
		t.Fatalf("got %s", got)
	}
}

func TestStripForView(t *testing.T) {
	view, id := StripForView(TypeLankong, `{"connection_id":3,"album_ids":["1"],"api_token":"tok","base_url":"u"}`)
	if id == nil || *id != 3 || strings.Contains(view, "tok") || !strings.Contains(view, "album_ids") {
		t.Fatalf("got %s %v", view, id)
	}
	raw, id := StripForView(TypeLankong, `{"api_token":"x"}`)
	if id != nil || !strings.Contains(raw, "api_token") {
		t.Fatal("unreferenced config must stay as is")
	}
}

func TestURLCacheRestoreOnlyMatchingConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "url-cache.json")
	disk := `{"1":{"config_hash":"` + ConfigHash("a") + `","urls":["u1","u2"]},"2":{"config_hash":"` + ConfigHash("old") + `","urls":["x"]}}`
	if err := os.WriteFile(path, []byte(disk), 0o644); err != nil {
		t.Fatal(err)
	}
	c := NewURLCache(path)
	n := c.Restore([]SourceRef{{ID: 1, Config: "a"}, {ID: 2, Config: "new"}, {ID: 3, Config: "c"}})
	if n != 1 || *c.Len(1) != 2 || c.Len(2) != nil {
		t.Fatalf("restored %d", n)
	}
}

func TestUniqueName(t *testing.T) {
	taken := map[string]bool{"S3 · a": true}
	if got := uniqueName(taken, "S3 · a"); got != "S3 · a (2)" {
		t.Fatal(got)
	}
	if got := uniqueName(taken, "S3 · a"); got != "S3 · a (3)" {
		t.Fatal(got)
	}
}
