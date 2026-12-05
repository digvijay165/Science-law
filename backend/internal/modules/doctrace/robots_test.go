package doctrace

import "testing"

func TestRobotsAllowsPath(t *testing.T) {
	robots := "User-agent: *\nDisallow: /private\nAllow: /private/feed.xml\n\nUser-agent: BadBot\nDisallow: /\n"
	cases := map[string]bool{"/news/rss.xml": true, "/private/x": false, "/private/feed.xml": true}
	for p, want := range cases {
		if got := RobotsAllowsPath(robots, "LegalEaseAI-DocTrace", p); got != want {
			t.Errorf("%s: got %v want %v", p, got, want)
		}
	}
	if RobotsAllowsPath("User-agent: legaleaseai-doctrace\nDisallow: /\n", "LegalEaseAI-DocTrace", "/feed") {
		t.Fatal("agent-specific disallow ignored")
	}
	if !RobotsAllowsPath("", "x", "/feed") {
		t.Fatal("empty robots.txt should allow")
	}
}
