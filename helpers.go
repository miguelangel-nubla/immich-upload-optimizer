package main

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
)

func humanReadableSize(size int64) string {
	const (
		_  = iota // ignore first value by assigning to blank identifier
		KB = 1 << (10 * iota)
		MB
		GB
		TB
	)

	switch {
	case size >= TB:
		return fmt.Sprintf("%.2f TB", float64(size)/TB)
	case size >= GB:
		return fmt.Sprintf("%.2f GB", float64(size)/GB)
	case size >= MB:
		return fmt.Sprintf("%.2f MB", float64(size)/MB)
	case size >= KB:
		return fmt.Sprintf("%.2f KB", float64(size)/KB)
	default:
		return fmt.Sprintf("%d bytes", size)
	}
}

func isValidFilename(s string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	return re.MatchString(s)
}

// markSameOrigin sets Sec-Fetch-Site on requests whose Origin is the host they were sent to.
// Immich 4 blocks cross-origin requests that use the session cookie. Without Sec-Fetch-Site, which browsers
// omit on plain HTTP, it compares Origin with Host, and Host is replaced when forwarding to the upstream.
func markSameOrigin(r *http.Request) {
	if r.Header.Get("Sec-Fetch-Site") != "" {
		return
	}
	origin, err := url.Parse(r.Header.Get("Origin"))
	if err == nil && origin.Host != "" && origin.Host == r.Host {
		r.Header.Set("Sec-Fetch-Site", "same-origin")
	}
}
