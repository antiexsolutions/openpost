package suite

import (
	"net/url"
	"strings"
	"testing"
)

const three = `[{"id":"a","name":"A","url":"https://a.test/"},{"id":"b","name":"B","url":"https://b.test"},{"id":"c","name":"C","url":"https://c.test"}]`

func must(t *testing.T, self string) *Config {
	t.Helper()
	c, err := Parse(Settings{Name: "Suite", Self: self, Apps: three, LogoutURL: "https://login.test/api/logout", ClientID: "id-" + self})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNoAppsMeansNoSuite(t *testing.T) {
	if c, err := Parse(Settings{Self: "a"}); c != nil || err != nil {
		t.Fatalf("got %v, %v", c, err)
	}
}

func TestParseRefusesBadLists(t *testing.T) {
	for name, s := range map[string]Settings{
		"not json":         {Self: "a", Apps: "a,b"},
		"self not listed":  {Self: "x", Apps: three},
		"script address":   {Self: "a", Apps: `[{"id":"a","name":"A","url":"javascript:alert(1)"}]`},
		"repeated id":      {Self: "a", Apps: `[{"id":"a","name":"A","url":"https://a.test"},{"id":"a","name":"B","url":"https://b.test"}]`},
		"no name":          {Self: "a", Apps: `[{"id":"a","url":"https://a.test"}]`},
		"logout no client": {Self: "a", Apps: three, LogoutURL: "https://login.test/out"},
	} {
		if c, err := Parse(s); err == nil {
			t.Errorf("%s: accepted %+v", name, c)
		}
	}
}

// Follows the redirects from every starting app: the provider comes first, every
// app is visited once, and the walk ends on the first app's login page.
func TestSignoutVisitsEveryAppOnce(t *testing.T) {
	for _, start := range []string{"a", "b", "c"} {
		u, _ := url.Parse(must(t, start).NextSignout("", ""))
		if u.Host != "login.test" || u.Query().Get("client_id") != "id-"+start {
			t.Fatalf("%s: first stop %s", start, u)
		}
		back, _ := url.Parse(u.Query().Get("post_logout_redirect_uri"))
		if back.Host != start+".test" || back.Path != SignoutPath {
			t.Fatalf("%s: returns to %s", start, back)
		}
		visited := []string{start}
		here, from, state := start, "", u.Query().Get("state")
		for i := 0; ; i++ {
			if i > 5 {
				t.Fatalf("%s: never ends, visited %v", start, visited)
			}
			next, _ := url.Parse(must(t, here).NextSignout(from, state))
			if next.Path == "/login" {
				if next.Host != start+".test" {
					t.Fatalf("%s: ends at %s", start, next)
				}
				break
			}
			here, from, state = strings.TrimSuffix(next.Host, ".test"), next.Query().Get("from"), ""
			visited = append(visited, here)
		}
		if len(visited) != 3 {
			t.Fatalf("%s: visited %v", start, visited)
		}
	}
}

func TestSignoutNeverLeavesTheSuite(t *testing.T) {
	for _, from := range []string{"evil", "https://evil.test", "//evil.test"} {
		if got := must(t, "a").NextSignout(from, ""); !strings.HasPrefix(got, "https://b.test/") || strings.Contains(got, "evil") {
			t.Errorf("from=%q goes to %s", from, got)
		}
	}
}

func TestTrusted(t *testing.T) {
	c := must(t, "a")
	for ref, want := range map[string]bool{
		"https://b.test/":           true,
		"https://a.test/settings":   true,
		"http://a.test/":            false,
		"https://a.test.evil.test/": false,
		"https://evil.test/?a.test": false,
		"":                          false,
	} {
		if got := c.Trusted(ref); got != want {
			t.Errorf("Trusted(%q) = %v", ref, got)
		}
	}
}
