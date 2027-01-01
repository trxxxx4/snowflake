package proxy

import (
	"errors"
	"net/http"
	"net/url"
	"proxy/internal/balancer"
)

type Handler struct {
	Pool *balancer.Pool
}

func NewHandler(target []*url.URL) (*Handler, error) {
	if len(target) == 0 {
		return nil, errors.New("no urls for backends")
	}
	pool := balancer.NewPool(target)
	return &Handler{
		Pool: pool,
	}, nil
}

func (h *Handler) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {

}
