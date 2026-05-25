package main

import "github.com/gibbsface/pokedex/internal/pokeapi"

const PROMPT = "Pokedex > "
const OFFSET = "\t"
const CACHE_INTERVAL = 3
const MAP_PAGE_LENGTH = 5
const DEFAULT_VERBY = true

type state struct {
	nextMapPage int
	prevMapPage int
	verby       bool
	arg         string
	pokedex     *[]string
	api         *pokeapi.API
}
