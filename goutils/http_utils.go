package utils

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
)

func Get(url string, respBody interface{}, apiKey string) error {
	// Create a new GET request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	// Add authorization and set content-type header
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apiKey", apiKey)

	// Send the HTTP request and handle the response
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Decode the response body onto out dto
	if err := json.NewDecoder(resp.Body).Decode(respBody); err != nil {
		return err
	}

	return nil
}

func Post(url string, reqBody interface{}, respBody interface{}) error {
	// Marshal the request body into JSON
	requestBodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	// Create a new POST request with the JSON body
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBodyBytes))
	if err != nil {
		return err
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")

	// Create a custom HTTP client with TLS configuration
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	// Send the HTTP request and handle the response
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bb, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(bb, &respBody)
	if err != nil {
		return err
	}

	return nil
}
