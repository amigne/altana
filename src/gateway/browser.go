package main

import (
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"strings"
	"time"
)

// browserPath is where the remote browser is served. Selkies has the same path as its prefix.
const browserPath = "/browser/"

// newBrowser forwards requests to Selkies. The container of Chromium is the least trusted one: it learns nothing about
// the session of the user, and cannot set a cookie for this host.
func newBrowser(c config) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(c.browser)
			r.Out.Host = r.In.Host
			r.Out.Header.Del("Cookie")
			r.Out.Header.Del("Authorization")
			for name := range r.Out.Header {
				if strings.HasPrefix(name, "Remote-") || strings.HasPrefix(name, "X-Forwarded-") {
					r.Out.Header.Del(name)
				}
			}
		},
		ModifyResponse: func(response *http.Response) error {
			response.Header.Del("Set-Cookie")
			response.Header.Del("Service-Worker-Allowed")
			return nil
		},
		// The environment does not choose the way to the browser.
		Transport: &http.Transport{
			DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
			MaxIdleConnsPerHost: 16,
			IdleConnTimeout:     time.Minute,
		},
		// The picture and the sound are sent as they come.
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() == nil {
				slog.Error("The remote browser does not answer", "error", err)
			}
			w.WriteHeader(http.StatusBadGateway)
		},
	}
}
