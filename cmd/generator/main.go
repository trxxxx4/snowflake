package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"proxy/models"
	"strconv"
)

type Category struct {
	Names      []string
	Adjectives []string
	Features   []string
}

var categories = []Category{
	{
		Names:      []string{"Keyboard", "Mouse"},
		Adjectives: []string{"Wireless", "Compact", "Gaming"},
		Features:   []string{"RGB lighting", "USB-C charging"},
	},
	{
		Names:      []string{"Monitor", "Display"},
		Adjectives: []string{"Curved", "UltraWide", "Portable"},
		Features:   []string{"144 Hz refresh rate", "IPS panel"},
	},
}

func generate(i int, rng *rand.Rand) models.Item {

	category := categories[rng.Intn(len(categories))]
	name := category.Names[rng.Intn(len(category.Names))]
	adjective := category.Adjectives[rng.Intn(len(category.Adjectives))]
	feature := category.Features[rng.Intn(len(category.Features))]

	item := models.Item{
		ID:          i + 1,
		Name:        fmt.Sprintf("%s %s", adjective, name),
		Description: fmt.Sprintf("%s with %s.", name, feature),
		Price:       1000 + rng.Intn(99001),
	}
	return item
}

func main() {
	iterations, err := strconv.Atoi(os.Getenv("ITERATIONS"))
	if err != nil {
		log.Fatalln("not valid iterations ENV value")
	}
	rng := rand.New(rand.NewSource(42))
	items := make([]models.Item, 0, iterations)
	for i := 0; i < iterations; i++ {
		item := generate(i, rng)
		items = append(items, item)

	}
	bItems, err := json.Marshal(items)
	if err != nil {
		log.Fatalln(err)
	}

	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalln("mkdir error:", err)

	}

	if err := os.WriteFile("data/items.json", bItems, 0644); err != nil {
		log.Fatalln(err)
	}
}
