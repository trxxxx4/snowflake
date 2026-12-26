package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

type Handler struct {
	reverseProxy *httputil.ReverseProxy
}

func NewHandler(target *url.URL) *Handler

func (h *Handler) Handle(
	w http.ResponseWriter,
	r *http.Request,
)
