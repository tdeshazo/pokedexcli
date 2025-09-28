package pokeapi

import (
	"fmt"
	"io"
	"net/http"
)

type Error struct {
	StatusCode int
	Body       string // small snippet to help debugging
}

func (e *Error) Error() string {
	return fmt.Sprintf("api error: status=%d body=%s", e.StatusCode, e.Body)
}

// checkErr turns non-2xx into *Error.
func checkErr(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	_ = resp.Body.Close()
	return &Error{StatusCode: resp.StatusCode, Body: string(b)}
}
