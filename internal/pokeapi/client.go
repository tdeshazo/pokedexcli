package pokeapi

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// Option pattern for configurability.
type Option func(*Client)

func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.httpClient.Timeout = d }
}
func WithHeader(k, v string) Option {
	return func(c *Client) { c.defaultHeaders[k] = []string{v} }
}
func WithTransport(rt http.RoundTripper) Option {
	return func(c *Client) { c.httpClient.Transport = rt }
}
func WithBaseURL(raw string) Option {
	return func(c *Client) {
		if u, err := url.Parse(raw); err == nil {
			c.baseURL = u
		}
	}
}

type Client struct {
	baseURL        *url.URL
	httpClient     *http.Client
	defaultHeaders http.Header
}

// New returns a reusable, concurrency-safe client with sane Transport defaults.
func New(base string, opts ...Option) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil {
		return nil, err
	}

	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	tr := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	c := &Client{
		baseURL:    u,
		httpClient: &http.Client{Transport: tr, Timeout: 30 * time.Second},
		defaultHeaders: http.Header{
			"User-Agent": []string{"myapp/1.0"},
			"Accept":     []string{"application/json"},
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.httpClient.Transport = headerRoundTripper{
		next:    c.httpClient.Transport,
		headers: c.defaultHeaders,
	}
	return c, nil
}

type headerRoundTripper struct {
	next    http.RoundTripper
	headers http.Header
}

func (h headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	for k, vals := range h.headers {
		if req.Header.Get(k) == "" {
			for _, v := range vals {
				req.Header.Add(k, v)
			}
		}
	}
	return h.next.RoundTrip(req)
}

// newRequest resolves path against base and creates a request with ctx.
func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	rel, err := url.Parse(path)
	if err != nil {
		return nil, err
	}
	u := c.baseURL.ResolveReference(rel)
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	return req, nil
}
