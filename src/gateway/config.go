package main

import (
	"fmt"
	"net/url"
	"os"
	"time"
)

// config holds the settings of the gateway, which Compose gives as environment variables.
type config struct {
	// host is the only host name that the gateway serves.
	host string
	// login is the address of Authelia, and browser that of Selkies.
	login, browser *url.URL
	// sessionCheckInterval is the time between two checks of the session of an open WebSocket.
	sessionCheckInterval time.Duration
}

func readConfig() (config, error) {
	// An ended session must close its WebSockets within 60 seconds, even if one check fails (AU-5).
	c := config{host: os.Getenv("ALTANA_HOST"), sessionCheckInterval: 15 * time.Second}
	if c.host == "" {
		return c, fmt.Errorf("ALTANA_HOST is not set")
	}
	var err error
	if c.login, err = readURL("LOGIN_URL"); err != nil {
		return c, err
	}
	if c.browser, err = readURL("BROWSER_URL"); err != nil {
		return c, err
	}
	return c, nil
}

func readURL(name string) (*url.URL, error) {
	address, err := url.Parse(os.Getenv(name))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if address.Scheme != "http" || address.Host == "" {
		return nil, fmt.Errorf("%s is not an http address", name)
	}
	return address, nil
}
