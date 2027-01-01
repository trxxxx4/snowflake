package balancer

import (
	"context"
	"net/http"
	"strings"
	"time"
)

type Checker struct {
	pool   *Pool
	client *http.Client
}

func NewChecker(pool *Pool, interval time.Duration) *Checker {
	client := &http.Client{
		Timeout: interval,
	}
	return &Checker{
		pool:   pool,
		client: client,
	}

}

func (c *Checker) Run(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for i := range c.pool.nodes {
				select {
				case <-ctx.Done():
					return
				default:

					alive := c.Check(c.pool.nodes[i])
					c.pool.SetAlive(c.pool.nodes[i], alive)

				}
			}
		}
	}
}

func (c *Checker) Check(node *Node) bool {
	url := strings.TrimRight(node.URL.String(), "/")
	req, _ := http.NewRequest(
		"GET", url+"/healthz", nil,
	)

	resp, _ := c.client.Do(req)

	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return true
	} else {
		return false
	}

}
