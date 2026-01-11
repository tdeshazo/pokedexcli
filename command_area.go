package main

import (
	"errors"
	"fmt"
)

type mapDirection int

const (
	mapForward mapDirection = iota
	mapBackward
)

func runMap(cfg *config, dir mapDirection) error {
	var url *string

	switch dir {
	case mapForward:
		url = cfg.nextLocationsURL
	case mapBackward:
		url = cfg.prevLocationsURL
	default:
		return errors.New("Illegal option")
	}

	res, err := cfg.pokeapiClient.GetLocations(url)

	if err != nil {
		return err
	}

	cfg.nextLocationsURL = res.Next
	cfg.prevLocationsURL = res.Previous

	for _, area := range res.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandMap(cfg *config) error {
	return runMap(cfg, mapForward)
}

func commandMapB(cfg *config) error {
	return runMap(cfg, mapBackward)
}
