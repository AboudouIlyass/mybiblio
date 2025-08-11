// Package biblio provides utility functions for HTTP request handling,
// template rendering, and error page management in Go web applications.
package biblio

import (
	"net/http"
	"os"
)

type Helpers struct{} // Helpers is an empty struct that serves as a receiver for helper methods.

var Help Helpers

// Data represents the structure for error page template data.
type Data struct {
	Error   string
	StatusE string
}

// check the connection if is on
// else return error
func (a *Helpers) CheckConnection() error {
	_, err := http.Get("https://google.com")
	if err != nil {
		return err
	}
	return nil
}

// appends text to a file.
// creating it if it does not exist.
func AppendToFile(fileName, text string) {
	file, err := os.OpenFile("history.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		return
	}
	file.WriteString(text)
}
