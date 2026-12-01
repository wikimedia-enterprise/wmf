package wmf

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func getRetryAfterValue(res *http.Response) (*time.Duration, error) {
	for _, val := range res.Header["Retry-After"] {
		if _, err := time.Parse(http.TimeFormat, val); err == nil {
			continue
		}

		rvl, err := strconv.Atoi(val)
		if err != nil {
			return nil, err
		}

		val := time.Second * time.Duration(rvl)
		return &val, nil
	}

	return nil, nil
}

func getErrorString(res *http.Response) (string, error) {
	bdy, err := getErrorBody(res)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s:%s", res.Status, bdy), nil
}

// getErrorBody reads and closes the response body and returns it without whitespace.
func getErrorBody(res *http.Response) (string, error) {
	dta, err := io.ReadAll(res.Body)
	defer func() { _ = res.Body.Close() }()

	if err != nil {
		return "", err
	}

	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '\n' {
			return -1
		}

		return r
	}, string(dta)), nil
}

func defaultTrace(c *Client) {
	c.Tracer = func(context context.Context, attributes map[string]string) (func(err error, msg string), context.Context) {
		return func(err error, msg string) {
		}, context
	}
}
