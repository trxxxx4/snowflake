package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"proxy/models"
)

func main() {

	port := flag.Int("port", 8000, "port of backends running")
	path := flag.String("path", "data/items.json", "path to the data.json")
	// Обязательно вызываем Parse() до обращения к переменной
	flag.Parse()

	bData, err := os.ReadFile(*path)
	if err != nil {
		fmt.Println(err)
	}
	var data []models.Item
	err = json.Unmarshal(bData, data)
	if err != nil {
		fmt.Println(err)
	}

	catalog := models.Catalog{Items: data}
	for i := range data {
		catalog.ByID[i+1] = data[i]
	}

	mux :=

		http.ListenAndServe(port)
}
