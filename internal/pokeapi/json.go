package pokeapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

// Returns a reader for a JSON body and sets Content-Type later.
func encodeJSON(v any) (io.ReadSeeker, error) {
	if v == nil {
		return bytes.NewReader(nil), nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(b), nil
}

// DecodeJSON decodes response JSON into dst and closes the body.
func decodeJSON(resp *http.Response, dst any) error {
	defer resp.Body.Close()
	if dst == nil || resp.StatusCode == http.StatusNoContent {
		io.Copy(io.Discard, resp.Body)
		return nil
	}
	dec := json.NewDecoder(resp.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
