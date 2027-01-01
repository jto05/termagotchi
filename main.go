package main

import (
	"fmt"
	"time"

	"terma/internal/pet"
)

func main() {
	// NOTE: testing for now :p
	now := time.Now()

	p := pet.New("BLAH!")
	fmt.Printf("at init: %+v\n", p)

	// set pet to be 10 min old
	p.LastUpdated = now.Add(-10 * time.Minute)

	p.Advance(now)
	fmt.Printf("after 10 min: %+v\n", p)

	p.Feed()
	fmt.Printf("after feed: %+v\n", p)
}
