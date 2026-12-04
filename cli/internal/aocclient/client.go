package aocclient

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
)

const defaultTimeout = 30 * time.Second

// Client wraps authenticated HTTP calls to Advent of Code.
type Client struct {
	BaseURL       string
	SessionCookie string
	HTTPClient    *http.Client
	UserAgent     string
}

// Get performs an HTTP GET request against the given Advent of Code path (e.g. "/2018/day/18/input").
func (c Client) Get(ctx context.Context, path string) ([]byte, error) {
	return c.do(ctx, http.MethodGet, path, nil, "")
}

// PostForm performs an application/x-www-form-urlencoded POST request against the given path.
func (c Client) PostForm(ctx context.Context, path string, form url.Values) ([]byte, error) {
	return c.do(ctx, http.MethodPost, path, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
}

func (c Client) do(
	ctx context.Context,
	method string,
	path string,
	body io.Reader,
	contentType string,
) ([]byte, error) {
	baseURL := strings.TrimRight(c.BaseURL, "/")
	if baseURL == "" {
		baseURL = consts.AdventOfCodeURL
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}

	userAgent := strings.TrimSpace(c.UserAgent)
	if userAgent == "" {
		userAgent = consts.DefaultUserAgent
	}

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	targetURL := baseURL + path

	request, err := http.NewRequestWithContext(ctx, method, targetURL, body)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to build request: url=%s", targetURL)
	}

	request.Header.Set("User-Agent", userAgent)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	if c.SessionCookie != "" {
		request.AddCookie(&http.Cookie{
			Name:     "session",
			Value:    c.SessionCookie,
			Domain:   ".adventofcode.com",
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
		})
	}

	response, err := httpClient.Do(request)
	if err != nil {
		return nil, errors.Wrapf(err, "request failed: url=%s", targetURL)
	}
	defer response.Body.Close()

	respBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to read response body: url=%s", targetURL)
	}

	if response.StatusCode != http.StatusOK {
		return nil, errors.Errorf("unexpected status=%d, url=%s", response.StatusCode, targetURL)
	}

	return respBody, nil
}
