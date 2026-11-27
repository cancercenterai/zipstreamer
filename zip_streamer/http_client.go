package zip_streamer

import (
	"errors"
	"net"
	"net/http"
	"time"
)

// No overall request timeout: a file body may take long to stream. The timeouts below stop a
// silent upstream from holding a request and its goroutine forever.
var httpClient = &http.Client{
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          100,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		if !IsUrlAllowed(req.URL) {
			return errors.New("redirect to a URL that is not allowed")
		}
		return nil
	},
}
