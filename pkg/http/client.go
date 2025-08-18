package http

import "net/http"

//go:generate mockgen -source=client.go -destination=client-mock-test.go -package=http
type HttpClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client struct {
	Client HttpClient
}

func NewClient(client HttpClient) *Client {
	return &Client{client}
}

func (c *Client) Do(req *http.Request) (*http.Response, error) {
	return c.Client.Do(req)
}
