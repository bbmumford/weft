/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */
package weft

import (
	"net/http"
)

// GetUserAgent extracts the User-Agent header from the HTTP request
func GetUserAgent(r *http.Request) string {
	return r.Header.Get("User-Agent")
}
