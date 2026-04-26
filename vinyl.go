package main

import (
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

func createVinyl(id int, title string, artist string, price float64) {
	mu.Lock()
	defer mu.Unlock()
	v := new(Vinyl)
	v.Id = id
	v.Title = title
	v.Artist = artist
	v.Price = price
	vinyls[id] = *v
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
