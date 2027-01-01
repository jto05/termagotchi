/*
pet.go handles
*/
package pet

import (
	"errors"
)

const MAX = 100

type Pet struct {
	isEgg     bool
	isAsleep  bool
	Fullness  float32
	Happiness float32
	Energy    float32
	Hygiene   float32
}

func (p *Pet) Feed() error {
	if p.isEgg {
		return errors.New("is an egg")
	}

	return nil
}

func (p *Pet) Clean() error {
	return nil
}

func (p *Pet) Played(won bool) error {
	return nil
}

func (p *Pet) ToggleSleep() error {
	return nil
}
