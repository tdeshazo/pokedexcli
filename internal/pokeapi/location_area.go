package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocations(pageURL *string) (ListAreas, error) {
	// Uninitialized next/prev
	url := baseURL + "/location-area"

	// Supplied by ListArea
	if pageURL != nil {
		url = *pageURL
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ListAreas{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ListAreas{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return ListAreas{}, err
	}

	locationsResp := ListAreas{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return ListAreas{}, err
	}

	return locationsResp, nil
}
