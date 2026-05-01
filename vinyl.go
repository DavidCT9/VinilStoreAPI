package main

import (
	"fmt"
	"sync"
)

type Vinyl struct {
	Id     int     `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var (
	vinyls = make(map[int]Vinyl)
	mu     sync.RWMutex
)

func createVinyl(id int, title string, artist string, price float64) (Vinyl, error) {
	mu.Lock()
	defer mu.Unlock()
	if _, exists := vinyls[id]; exists {
		return Vinyl{}, fmt.Errorf("album with id %d already exists, use a unique id", id)
	}

	v := Vinyl{
		Id:     id,
		Title:  title,
		Artist: artist,
		Price:  price,
	}
	vinyls[id] = v

	return v, nil
}

func getVinyl(id int) (Vinyl, bool) {
	mu.RLock()
	defer mu.RUnlock()

	foundVinyl, ok := vinyls[id]
	return foundVinyl, ok
}

func getAllVinyls() []Vinyl {
	mu.RLock()
	defer mu.RUnlock()

	vinylsArray := make([]Vinyl, 0, len(vinyls))
	for _, vinyl := range vinyls {
		vinylsArray = append(vinylsArray, vinyl)
	}
	return vinylsArray
}

func initDefaultAlbums() {
	createVinyl(1, "Blue Train", "John Coltrane", 56.99)
	createVinyl(2, "Time Out", "Dave Brubeck", 37.99)
	createVinyl(3, "Flying Beagle", "Himiko Kikuchi", 69.99)
}
