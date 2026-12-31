// Package suite describes the group of separate apps this instance belongs to:
// the entries of the shared top bar, and the order in which one sign-out visits
// every app. With no apps configured the instance stands alone and shows no bar.
//
// The rules here are a contract between the apps ("Suite top bar" in
// docs/reference/configuration/environment-variables.md): every app serves
// ConfigPath and SignoutPath and behaves the same.
package suite

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

const (
	ConfigPath  = "/api/v1/suite/config"
	SignoutPath = "/api/v1/suite/signout"

	// stateProvider marks the return from the login provider's own sign-out.
	stateProvider = "provider"
)

// App is one entry of the top bar. URL is the app's public address.
type App struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Config is a validated suite. Self is the id of the app that serves it.
type Config struct {
	Name    string `json:"name"`
	Logo    string `json:"logo,omitempty"`
	Self    string `json:"self"`
	Apps    []App  `json:"apps"`
	Signout string `json:"signout"`

	logoutURL string
	clientID  string
}

// Settings are the raw values from the environment.
type Settings struct {
	Name, Logo, Self string
	Apps             string // JSON list of {id, name, url}, the same in every app
	LogoutURL        string // the login provider's end-session address
	ClientID         string // this app's client id at the provider
}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// Parse returns nil without an error when no suite is configured.
func Parse(s Settings) (*Config, error) {
	if strings.TrimSpace(s.Apps) == "" {
		return nil, nil
	}
	var apps []App
	if err := json.Unmarshal([]byte(s.Apps), &apps); err != nil {
		return nil, fmt.Errorf("apps is not a JSON list of {id, name, url}: %w", err)
	}
	c := &Config{
		Name: strings.TrimSpace(s.Name), Logo: strings.TrimSpace(s.Logo), Self: strings.TrimSpace(s.Self),
		Signout: SignoutPath, clientID: strings.TrimSpace(s.ClientID),
	}
	seen := map[string]bool{}
	for _, a := range apps {
		if !idPattern.MatchString(a.ID) || seen[a.ID] {
			return nil, fmt.Errorf("app id %q is missing, repeated or not lowercase letters, digits and dashes", a.ID)
		}
		if strings.TrimSpace(a.Name) == "" {
			return nil, fmt.Errorf("app %q has no name", a.ID)
		}
		base, err := httpURL(a.URL)
		if err != nil {
			return nil, fmt.Errorf("app %q: %w", a.ID, err)
		}
		seen[a.ID] = true
		c.Apps = append(c.Apps, App{ID: a.ID, Name: strings.TrimSpace(a.Name), URL: base})
	}
	if !seen[c.Self] {
		return nil, fmt.Errorf("this app (%q) is not in the list of apps", c.Self)
	}
	if c.Logo != "" {
		if _, err := httpURL(c.Logo); err != nil {
			return nil, fmt.Errorf("logo: %w", err)
		}
	}
	if s.LogoutURL != "" {
		out, err := httpURL(s.LogoutURL)
		if err != nil {
			return nil, fmt.Errorf("logout address: %w", err)
		}
		if c.clientID == "" {
			return nil, errors.New("the logout address needs a client id")
		}
		c.logoutURL = out
	}
	return c, nil
}

func httpURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("needs a plain http or https address")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func (c *Config) index(id string) int {
	for i, a := range c.Apps {
		if a.ID == id {
			return i
		}
	}
	return -1
}

// NextSignout says where the browser goes after this app ended its own session.
// The app where the person pressed the button first visits the login provider,
// so nobody can sign straight back in, then every other app in list order, and
// ends on its own login page. Every address comes from the configuration, never
// from the request.
func (c *Config) NextSignout(from, state string) string {
	self := c.index(c.Self)
	switch {
	case state == stateProvider:
		from = c.Self
	case from == "" && c.logoutURL != "":
		q := url.Values{}
		q.Set("client_id", c.clientID)
		q.Set("post_logout_redirect_uri", c.Apps[self].URL+SignoutPath)
		q.Set("state", stateProvider)
		return c.logoutURL + "?" + q.Encode()
	case c.index(from) < 0:
		from = c.Self
	}
	next := c.Apps[(self+1)%len(c.Apps)]
	if next.ID == from {
		return next.URL + "/login?signed_out=1"
	}
	return next.URL + SignoutPath + "?from=" + url.QueryEscape(from)
}

// Trusted reports whether a request was started from a page of the suite. A
// browser keeps the first page's Referer through every redirect, so a link on
// any other site cannot sign people out.
func (c *Config) Trusted(referer string) bool {
	r, err := url.Parse(referer)
	if err != nil || r.Host == "" {
		return false
	}
	for _, a := range c.Apps {
		if u, err := url.Parse(a.URL); err == nil && u.Scheme == r.Scheme && strings.EqualFold(u.Host, r.Host) {
			return true
		}
	}
	return false
}

// SelfURL is this app's public address.
func (c *Config) SelfURL() string { return c.Apps[c.index(c.Self)].URL }
