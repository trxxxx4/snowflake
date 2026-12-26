package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	httpPackage "proxy/cmd/backend/http"
	"proxy/models"
)

func main() {

	port := flag.String("port", ":8000", "port of backends running")
	path := flag.String("path", "data/items.json", "path to the data.json")
	// Обязательно вызываем Parse() до обращения к переменной
	flag.Parse()

	bData, err := os.ReadFile(*path)
	if err != nil {
		fmt.Println(err)
	}
	var data []models.Item
	err = json.Unmarshal(bData, &data)
	if err != nil {
		fmt.Println(err)
	}

	catalog := models.Catalog{Items: data}
	catalogMap := make(map[int]models.Item, len(data))
	for i := range data {
		catalogMap[i+1] = data[i]
	}
	catalog.ByID = catalogMap

	mux := httpPackage.NewRouter(&catalog)

	if err = http.ListenAndServe(*port, mux); err != nil {
		log.Fatalln("listen_and_serve_error ", err)
	}
}
