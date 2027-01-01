package balancer

import (
	"errors"
	"net/http/httputil"
	"net/url"
	"proxy/internal/proxy"
	"sync"
)

type Node struct {
	URL   *url.URL
	Proxy *httputil.ReverseProxy
	Alive bool
}

type Pool struct {
	//liveNodes []*Node
	nodes []*Node
	next  int
	mu    sync.Mutex
}

func NewPool(targets []*url.URL) *Pool {
	nodes := make([]*Node, 0, len(targets))

	for i := range targets {
		proxy := proxy.NewReverseProxy(targets[i])
		node := Node{
			URL:   targets[i],
			Proxy: proxy,
			Alive: true,
		}
		nodes = append(nodes, &node)

	}

	return &Pool{
		//liveNodes: nodes,
		nodes: nodes,

		next: 0,
	}
}

func (p *Pool) Next() (*Node, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	// 0 1 2 3 4
	// 1 2 3 4 5
	// 1 2 3 5

	for _ = range p.nodes {
		node := p.nodes[p.next]
		p.next = (p.next + 1) % len(p.nodes)

		if node.Alive == true {
			return node, nil
		}
	}

	return nil, errors.New("no active nodes")
}

func (p *Pool) SetAlive(node *Node, alive bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	node.Alive = alive
}
