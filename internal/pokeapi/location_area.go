package pokeapi

import (
	"encoding/json"
)

func (c *Client) GetLocations(pageURL *string) (ListAreas, error) {

	// Uninitialized next/prev
	url := baseURL + "/location-area"

	// Supplied by ListArea
	if pageURL != nil {
		url = *pageURL
	}

	dat, err := c.DoRequest(url)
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
