package wmf

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// ErrProjectNotFound appears when project was not found in the site matrix.
var ErrProjectNotFound = errors.New("project not found")

// ErrLanguageNotFound appears when language was not found in the site matrix.
var ErrLanguageNotFound = errors.New("language not found")

// ErrPageNotFound appears when page was not found on the website.
var ErrPageNotFound = errors.New("page not found")

// ErrUserNotFound appears when user was not found in the response payload.
var ErrUserNotFound = errors.New("user not found")

// ErrHTTPClientNotFound appears http client is set to null when new API client was created.
var ErrHTTPClientNotFound = errors.New("http client not found")

// ErrLiftWingModelNotFound appears when LiftWing model was not found in the configuration.
var ErrLiftWingModelNotFound = errors.New("liftwing model not found")

// ErrEntityNotFound appears when a Wikibase entity was not found.
var ErrEntityNotFound = errors.New("entity not found")

// Sentinels for HTTP failures
var (
	// ErrNotFound matches an HTTP 404 answer.
	ErrNotFound = errors.New("not found")
	// ErrForbidden matches an HTTP 403 answer.
	ErrForbidden = errors.New("forbidden")
	// ErrTooManyRequests matches an HTTP 429 answer.
	ErrTooManyRequests = errors.New("too many requests")
	// ErrServerError matches an HTTP 5xx answer.
	ErrServerError = errors.New("server error")
)

// HTTPError is an error from Wikimedia API with a status other than 200, 206 or 302.
//
// Exception: with Client.EnableRetryAfter set, 429 and 502-504 answers are retried
// inside the client and, when they finally fail, come back as *RetryAfterError or a
// plain error, not as *HTTPError, so the HTTP sentinels do not match them.
type HTTPError struct {
	StatusCode int
	// RetryAfter is the Retry-After header given in seconds, set for any status.
	// It is 0 when the header is absent, an HTTP date, or not a number.
	RetryAfter time.Duration
	URL        string
	// Status is the HTTP status line, for example "404 Not Found".
	Status string
	// Body is the response body without whitespace.
	Body string
}

// Error returns the same text the client returned before HTTPError existed.
func (e *HTTPError) Error() string {
	return fmt.Sprintf("wmf api call returned status not 200, 206 or 302 for url %s with error %s:%s", e.URL, e.Status, e.Body)
}

// Is matches the HTTP sentinels by status code.
func (e *HTTPError) Is(target error) bool {
	switch target {
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrForbidden:
		return e.StatusCode == http.StatusForbidden
	case ErrTooManyRequests:
		return e.StatusCode == http.StatusTooManyRequests
	case ErrServerError:
		return e.StatusCode >= 500 && e.StatusCode <= 599
	}

	return false
}

// ErrEntityRedirected is returned by GetWikibaseEntity when the entity was merged
// into another one: the answer holds only the target entity, under its own ID.
var ErrEntityRedirected = errors.New("entity redirected")

// Sentinels for MediaWiki Action API error codes
var (
	// ErrMaxLag matches the API error code "maxlag" (replicas are lagging).
	ErrMaxLag = errors.New("maxlag")
	// ErrRateLimited matches the API error code "ratelimited".
	ErrRateLimited = errors.New("ratelimited")
	// ErrReadOnly matches the API error code "readonly".
	ErrReadOnly = errors.New("readonly")
)

// Error generic structure for Actions API error response.
type Error struct {
	Type      string `json:"type,omitempty"`
	Message   string `json:"message,omitempty"`
	Code      string `json:"code,omitempty"`
	Info      string `json:"info,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	LowLimit  int    `json:"lowlimit,omitempty"`
	HighLimit int    `json:"highlimit,omitempty"`
	DocRef    string `json:"docref,omitempty"`
}

// Error returns the error object as JSON, the text the client returned before Error was an error type.
func (e *Error) Error() string {
	dta, err := json.Marshal(e)
	if err != nil {
		return e.Info
	}

	return string(dta)
}

// Is matches the API sentinels by error code.
func (e *Error) Is(target error) bool {
	switch target {
	case ErrMaxLag:
		return e.Code == "maxlag"
	case ErrRateLimited:
		return e.Code == "ratelimited"
	case ErrReadOnly:
		return e.Code == "readonly"
	}

	return false
}

// textError keeps an existing error text while still unwrapping to the underlying error.
type textError struct {
	msg string
	err error
}

func (e *textError) Error() string { return e.msg }
func (e *textError) Unwrap() error { return e.err }
