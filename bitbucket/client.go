package bitbucket

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
)

// Error represents a error from the bitbucket api.
type Error struct {
	APIError struct {
		Message string `json:"message,omitempty"`
		// Detail is a string on most endpoints, but an object on some (e.g. scope errors).
		Detail json.RawMessage `json:"detail,omitempty"`
		Fields json.RawMessage `json:"fields,omitempty"`
	} `json:"error,omitempty"`
	Type       string `json:"type,omitempty"`
	StatusCode int
	Method     string
	Endpoint   string
}

func (e Error) Error() string {
	message := e.APIError.Message
	if detail := e.APIError.Detail; len(detail) > 0 {
		var s string
		if err := json.Unmarshal(detail, &s); err == nil {
			message = fmt.Sprintf("%s: %s", message, s)
		} else {
			message = fmt.Sprintf("%s: %s", message, detail)
		}
	}

	if fields := e.APIError.Fields; len(fields) > 0 {
		message = fmt.Sprintf("%s %s", message, fields)
	}

	return fmt.Sprintf("API Error: %d %s %s %s", e.StatusCode, e.Method, e.Endpoint, message)
}

const (
	// BitbucketEndpoint is the fqdn used to talk to bitbucket
	BitbucketEndpoint string = "https://api.bitbucket.org/"
)

// Client is the base internal Client to talk to bitbuckets API. This should be a username and password
// the password should be a app-password.
type Client struct {
	Username         *string
	Password         *string
	OAuthToken       *string
	OAuthTokenSource oauth2.TokenSource
	HTTPClient       *http.Client
	// BaseURL is the API base URL, ending in "/". Empty means BitbucketEndpoint.
	BaseURL string
}

func (c *Client) baseURL() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	return BitbucketEndpoint
}

// Do Will just call the bitbucket api but also add auth to it and some extra headers
func (c *Client) Do(method, endpoint string, payload *bytes.Buffer, contentType string) (*http.Response, error) {
	absoluteendpoint := c.baseURL() + endpoint
	log.Printf("[DEBUG] Sending request to %s %s", method, absoluteendpoint)

	var bodyreader io.Reader

	if payload != nil {
		// The body is not logged: it can carry secrets such as webhook secrets
		// or the content of committed files.
		log.Printf("[DEBUG] With a payload of %d bytes", payload.Len())
		bodyreader = payload
	}

	req, err := http.NewRequest(method, absoluteendpoint, bodyreader)
	if err != nil {
		return nil, err
	}

	if c.Username != nil && c.Password != nil {
		log.Printf("[DEBUG] Setting Basic Auth")
		req.SetBasicAuth(*c.Username, *c.Password)
	}

	if c.OAuthToken != nil {
		log.Printf("[DEBUG] Setting Bearer Token")
		bearer := "Bearer " + *c.OAuthToken
		req.Header.Add("Authorization", bearer)
	}

	if c.OAuthTokenSource != nil {
		token, err := c.OAuthTokenSource.Token()
		if err != nil {
			return nil, err
		}

		token.SetAuthHeader(req)
	}

	if payload != nil && contentType != "" {
		// Can cause bad request when putting default reviews if set.
		req.Header.Add("Content-Type", contentType)
	}

	req.Close = true

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return resp, fmt.Errorf("%s %s: %w", method, endpoint, err)
	}
	log.Printf("[DEBUG] Response to %s %s: %s", method, endpoint, resp.Status)

	if resp.StatusCode >= 400 || resp.StatusCode < 200 {
		apiError := Error{
			StatusCode: resp.StatusCode,
			Method:     method,
			Endpoint:   endpoint,
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("%s %s: HTTP %d, reading the response body: %w", method, endpoint, resp.StatusCode, err)
		}

		log.Printf("[DEBUG] Resp Body: %s", string(body))

		err = json.Unmarshal(body, &apiError)
		if err != nil {
			apiError.APIError.Message = string(body)
		}

		return resp, error(apiError)

	}
	return resp, err
}

// Get is just a helper method to do but with a GET verb
func (c *Client) GetNext(next string, out interface{}) (*http.Response, error) {
	endpoint, ok := strings.CutPrefix(next, c.baseURL())
	if !ok {
		return nil, fmt.Errorf("unexpected pagination link %q", next)
	}

	res, err := c.Get(endpoint)
	if err != nil {
		return res, err
	}
	defer res.Body.Close()

	return res, json.NewDecoder(res.Body).Decode(out)
}

func (c *Client) Get(endpoint string) (*http.Response, error) {
	return c.Do("GET", endpoint, nil, "application/json")
}

// Post is just a helper method to do but with a POST verb
func (c *Client) Post(endpoint string, jsonpayload *bytes.Buffer) (*http.Response, error) {
	return c.Do("POST", endpoint, jsonpayload, "application/json")
}

// PostNonJson is just a helper method to do but with a POST verb without Json Header
func (c *Client) PostNonJson(endpoint string, payload *bytes.Buffer) (*http.Response, error) {
	return c.Do("POST", endpoint, payload, "")
}

// PostWithContentType is just a helper method to do but with a POST verb and a provided content type
func (c *Client) PostWithContentType(endpoint, contentType string, payload *bytes.Buffer) (*http.Response, error) {
	return c.Do("POST", endpoint, payload, contentType)
}

// Put is just a helper method to do but with a PUT verb
func (c *Client) Put(endpoint string, jsonpayload *bytes.Buffer) (*http.Response, error) {
	return c.Do("PUT", endpoint, jsonpayload, "application/json")
}

// PutOnly is just a helper method to do but with a PUT verb and a nil body
func (c *Client) PutOnly(endpoint string) (*http.Response, error) {
	return c.Do("PUT", endpoint, nil, "application/json")
}

// Delete is just a helper to Do but with a DELETE verb
func (c *Client) Delete(endpoint string) (*http.Response, error) {
	return c.Do("DELETE", endpoint, nil, "application/json")
}

// decodeJSON reads res.Body, closes it and decodes it as JSON into out.
func decodeJSON(res *http.Response, out any) error {
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}
