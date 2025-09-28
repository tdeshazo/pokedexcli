package pokeapi

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// GET /v2/location-area/
func (c *Client) ListAreas(ctx context.Context, p ListAreasParams) ([]ListAreas, error) {
	// build query string
	qs := url.Values{}
	if p.Limit > 0 {
		qs.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset > 0 {
		qs.Set("offset", strconv.Itoa(p.Offset))
	}

	// assemble path
	path := "/v2/location-area"
	if enc := qs.Encode(); enc != "" {
		path += "?" + enc
	}

	req, err := c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if err := checkErr(resp); err != nil {
		return nil, err
	}

	var out struct {
		Items []ListAreas `json:"results"`
	}
	if err := decodeJSON(resp, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

// TODO

// GET /v2/location-area/{id or name}
