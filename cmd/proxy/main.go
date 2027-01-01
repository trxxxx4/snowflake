package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"net/url"
	"os"
	"proxy/internal/balancer"
	"proxy/internal/proxy"
	"strconv"
	"strings"
	"time"
)

func main() {
	portRaw := (os.Getenv("PROXY_PORT"))
	PORT := strings.Trim(strings.TrimSpace(portRaw), `"'`)
	if PORT == "" {
		log.Fatalln("PROXY_PORT from .env is empty")
	}
	backendsQty := flag.Int("qty", 1, "deep of backend pool")
	flag.Parse()
	parsedURLs := []*url.URL{}
	if *backendsQty < 0 {
		log.Fatalln("invalid pool number")
	}
	for i := 1; i <= *backendsQty; i++ {
		str := "BACKEND_URL"
		urlRaw := strings.TrimSpace(os.Getenv(str + strconv.Itoa(i)))
		if urlRaw == "" {
			log.Fatalln("BACKEND_URL1 from .env is empty")
		}
		urlClean := strings.Trim(strings.TrimSpace(urlRaw), `"'`)
		parsedURL, err := url.Parse(urlClean)
		if err != nil {
			log.Fatal(err)
		}
		log.Println("Backend target: %s", parsedURL.String())
		parsedURLs = append(parsedURLs, parsedURL)
	}

	handler, err := proxy.NewHandler(parsedURLs)
	if err != nil {
		log.Fatalln(err)
	}

	checker := balancer.NewChecker(handler.Pool, time.Second)
	ctxMain, cancel := context.WithCancel(context.Background())
	defer cancel()
	go checker.Run(ctxMain)

	server := &http.Server{
		Addr:    PORT,
		Handler: handler,
	}
	log.Printf("Proxy listening on %s", PORT)

	err = server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
