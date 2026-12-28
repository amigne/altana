package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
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

	// database is the file that holds the records of the files.
	database                                                string
	downloadDirectory, uploadDirectory                      string
	downloadRetention, uploadRetention, incompleteRetention time.Duration
	cleanupInterval, transferGrace, stallTimeout            time.Duration
	deleteAfterTransfer                                     bool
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
	c.database = readString("DATABASE", "/data/altana.db")
	c.downloadDirectory = readString("DOWNLOAD_DIRECTORY", "/downloads")
	c.uploadDirectory = readString("UPLOAD_DIRECTORY", "/uploads")
	for _, setting := range []struct {
		name      string
		value     *time.Duration
		byDefault int
		maximum   int
	}{
		{"DOWNLOAD_RETENTION_SECONDS", &c.downloadRetention, 18000, 0},
		{"UPLOAD_RETENTION_SECONDS", &c.uploadRetention, 18000, 0},
		{"DOWNLOAD_INCOMPLETE_RETENTION_SECONDS", &c.incompleteRetention, 3600, 0},
		{"DOWNLOAD_CLEANUP_INTERVAL_SECONDS", &c.cleanupInterval, 60, 60},
		{"DOWNLOAD_TRANSFER_GRACE_SECONDS", &c.transferGrace, 600, 0},
		{"DOWNLOAD_STALL_TIMEOUT_SECONDS", &c.stallTimeout, 60, 0},
	} {
		if *setting.value, err = readSeconds(setting.name, setting.byDefault, setting.maximum); err != nil {
			return c, err
		}
	}
	if c.deleteAfterTransfer, err = strconv.ParseBool(readString("DOWNLOAD_DELETE_AFTER_TRANSFER", "true")); err != nil {
		return c, errors.New("DOWNLOAD_DELETE_AFTER_TRANSFER must be true or false")
	}
	return c, nil
}

func readString(name, byDefault string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return byDefault
}

// readSeconds reads a duration of at least one second. A maximum of 0 is that of a duration that remains reasonable.
func readSeconds(name string, byDefault, maximum int) (time.Duration, error) {
	if maximum == 0 {
		maximum = 10 * 365 * 24 * 3600
	}
	value, err := strconv.Atoi(readString(name, strconv.Itoa(byDefault)))
	if err != nil || value < 1 || value > maximum {
		return 0, fmt.Errorf("%s must be a number of seconds from 1 to %d", name, maximum)
	}
	return time.Duration(value) * time.Second, nil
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
