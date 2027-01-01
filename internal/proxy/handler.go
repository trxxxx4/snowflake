package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"proxy/internal/balancer"
)

type Handler struct {
	pool *balancer.Pool
}

func NewReverseProxy(target *url.URL) *httputil.ReverseProxy {
	return httputil.NewSingleHostReverseProxy(target)
}
func NewHandler(target *url.URL) *Handler {

}

func (h *Handler) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {

}
