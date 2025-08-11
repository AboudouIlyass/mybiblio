package biblio

import (
	"encoding/json"
	"net/http"
)

// sends a GET request to URL, decodes JSON response into result, and returns any error.
func (a *Helpers) Fetch(url string, result interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return err
	}
	return nil
}
