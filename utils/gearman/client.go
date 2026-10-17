package gearman

import (
	"github.com/mikespook/gearman-go/client"
)

type Client struct {
	c *client.Client
}

func New(addr string) (*Client, error) {
	c, err := client.New("tcp", addr)
	if err != nil {
		return nil, err
	}

	return &Client{
		c: c,
	}, nil
}
