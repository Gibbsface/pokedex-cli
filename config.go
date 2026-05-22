package main

const PROMPT = "Pokedex > "
const OFFSET = "\t"
const CACHE_INTERVAL = 5
const MAP_PAGE_LENGTH = 5
const DEFAULT_VERBY = true

type state struct {
	pokedex     []string
	nextMapPage int
	prevMapPage int
	verby       bool
}
