package models

type Item struct {
	ID          int
	Name        string
	Description string
	Price       int
}

type Catalog struct {
	Items []Item
	ByID  map[int]Item
}
