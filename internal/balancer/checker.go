package balancer

import (
	"context"
	"net/http"
	"strings"
	"time"
)

type Checker struct {
	pool     *Pool
	client   *http.Client
	interval time.Duration
}

func NewChecker(pool *Pool, interval time.Duration) *Checker {
	client := &http.Client{
		Timeout: time.Second,
	}
	return &Checker{
		pool:     pool,
		client:   client,
		interval: interval,
	}

}

func (c *Checker) Run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			nodes := c.pool.Nodes()
			for i := range nodes {
				select {
				case <-ctx.Done():
					return
				default:

					alive := c.Check(ctx, nodes[i])
					c.pool.SetAlive(nodes[i], alive)

				}
			}
		}
	}
}

func (c *Checker) Check(ctx context.Context, node *Node) bool {
	url := strings.TrimRight(node.URL.String(), "/")
	req, err := http.NewRequestWithContext(
		ctx, "GET", url+"/healthz", nil,
	)
	if err != nil {
		return false
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return true
	} else {
		return false
	}

}
