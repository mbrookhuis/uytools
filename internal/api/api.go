package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	BaseURL string
	Token   string
}

// Login retrieves the token and stores it in the client
func (c *Client) Login(user, pass string) error {
	body, _ := json.Marshal(map[string]string{"login": user, "password": pass})
	resp, err := http.Post(c.BaseURL+"/auth/login", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Assuming token is returned in a cookie or JSON body per your example
	// Extract token logic goes here...
	c.Token = "extracted_token_hash"
	return nil
}

// DoRequest is your general function for API calls
func (c *Client) DoRequest(method, endpoint string, queryParams map[string]string) (*http.Response, error) {
	req, _ := http.NewRequest(method, c.BaseURL+endpoint, nil)

	// Set the cookie as per your curl example
	cookie := &http.Cookie{Name: "pxt-session-cookie", Value: c.Token}
	req.AddCookie(cookie)

	q := req.URL.Query()
	for k, v := range queryParams {
		q.Add(k, v)
	}
	req.URL.RawQuery = q.Encode()

	return http.DefaultClient.Do(req)
}

// ExecuteRequest handles the Marshaling and Unmarshaling of API calls
func (c *Client) ExecuteRequest(method, endpoint string, payload interface{}, target interface{}) error {
	var body io.Reader
	if payload != nil {
		jsonData, _ := json.Marshal(payload)
		body = bytes.NewBuffer(jsonData)
	}

	req, _ := http.NewRequest(method, c.BaseURL+endpoint, body)
	req.Header.Set("Content-Type", "application/json")

	// Inject the session cookie
	if c.Token != "" {
		cookie := &http.Cookie{Name: "pxt-session-cookie", Value: c.Token}
		req.AddCookie(cookie)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("API error: %s", resp.Status)
	}

	// Decode the JSON response into the 'target' pointer provided
	return json.NewDecoder(resp.Body).Decode(target)
}
