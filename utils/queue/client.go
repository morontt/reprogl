package queue

import (
	"log"

	grm "github.com/mikespook/gearman-go/client"
)

const (
	TaskTrackingActivity = "tracking_activity"
	TaskCheckGeoLocation = "check_geolocation"
)

type Client struct {
	c      *grm.Client
	logger *log.Logger
}

func New(addr string, logger *log.Logger) (*Client, error) {
	c, err := grm.New("tcp", addr)
	if err != nil {
		return nil, err
	}

	return &Client{
		c:      c,
		logger: logger,
	}, nil
}

func (c *Client) Close() error {
	return c.c.Close()
}

func (c *Client) Put(taskName string, data []byte) error {
	c.logger.Printf("[Queue] put %s data: %s\n", taskName, data)
	_, err := c.c.DoBg(taskName, data, grm.JobNormal)

	return err
}
