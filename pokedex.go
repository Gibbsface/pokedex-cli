package main

import "sync"

type pokedex struct {
	mapPage [][]string
	area    map[string][]string
	pokemon map[string]map[string]any
	mu      sync.Mutex
}

func NewPokedex() *pokedex {
	return &pokedex{}
}
