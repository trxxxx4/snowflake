package main

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"proxy/internal/proxy"
	"strings"
)

func main() {
	portRaw := (os.Getenv("PROXY_PORT"))
	PORT := strings.Trim(strings.TrimSpace(portRaw), `"'`)
	if PORT == "" {
		log.Fatalln("PROXY_PORT from .env is empty")
	}

	urlRaw := strings.TrimSpace(os.Getenv("BACKEND_URL1"))
	if urlRaw == "" {
		log.Fatalln("BACKEND_URL1 from .env is empty")
	}
	urlClean := strings.Trim(strings.TrimSpace(urlRaw), `"'`)
	parsedURL, err := url.Parse(urlClean)
	if err != nil {
		log.Fatal(err)
	}
	handler := proxy.NewHandler(parsedURL)
	server := &http.Server{
		Addr:    PORT,
		Handler: handler,
	}
	log.Printf("Proxy listening on %s", PORT)
	log.Printf("Backend target: %s", parsedURL.String())
	err = server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
