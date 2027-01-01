/*
pet.go handles
*/
package pet

import (
	"errors"
	"time"
)

type Stage int

const (
	MAX              = 100
	HUNGRY_THRESHOLD = 90
	PLAY_THRESHOLD   = 10
)

// stages
const (
	Egg Stage = iota
	Baby
	Child
	Adult
)

type Pet struct {
	Name        string    `json:"name"`
	Stage       Stage     `json:"stage"` // Egg, Baby, Child, Adult
	Form        string    `json:"form"`  // form is set when becoming adult
	Fullness    float32   `json:"fullness"`
	Happiness   float32   `json:"happiness"`
	Energy      float32   `json:"energy"`
	Hygiene     float32   `json:"hygiene"`
	IsAsleep    bool      `json:"asleep"`
	AgeMinutes  int       `json:"ageMinutes"`
	GoodMinutes int       `json:"goodMinutes"` // becomes care score after adult; care = GoodMinutes/(AgeMinutes - 5)
	GamesWon    int       `json:"gamesWon"`
	LastUpdated time.Time `json:"lastUpdated"`
}

func (p *Pet) step() {
	if p.IsAsleep {
		p.Fullness += -2
		p.Happiness += -1.5
		p.Energy += 12
		p.Hygiene += -1
		p.clampStats()
	}

	p.Fullness += -4
	p.Happiness += -3
	p.Energy += -4
	p.Hygiene += -2
	p.clampStats()
}

func (p *Pet) Advance(now time.Time) {
	now = now.Round(0) // ensures system sleep does not interfere with clock

	// step for every minute of time passed since last updated
	for now.Sub(p.LastUpdated) >= time.Minute {
		p.step()
		p.LastUpdated = p.LastUpdated.Add(time.Minute)
	}
}

func (p *Pet) Feed() error {
	// check if feeding is possible
	if p.Stage == Egg {
		return errors.New("is an egg")
	}

	if p.IsAsleep {
		return errors.New("is sleeping")
	}

	if p.Fullness > HUNGRY_THRESHOLD {
		return errors.New("is full")
	}

	// update stats
	p.Fullness += 30
	p.Happiness += 10
	p.Hygiene += -5

	p.clampStats()
	return nil
}

func (p *Pet) Clean() error {
	// check if cleaning is possible
	if p.Stage == Egg {
		return errors.New("is an egg")
	}

	if p.IsAsleep {
		return errors.New("is sleeping")
	}

	// update stats
	p.Hygiene = MAX
	p.clampStats()
	return nil
}

func (p *Pet) Played(won bool) error {
	// check if playing is possible
	if p.Stage == Egg {
		return errors.New("is an egg")
	}

	if p.IsAsleep {
		return errors.New("is sleeping")
	}

	if p.Energy <= PLAY_THRESHOLD {
		return errors.New("is too tired")
	}

	if won {
		p.Happiness += 25
		p.Energy += -5
		p.Fullness += -5
		p.clampStats()
		return nil
	} else { // lost
		p.Happiness += 10
		p.Energy += -5
		p.Fullness += -5
		p.clampStats()
		return nil
	}
}

func (p *Pet) ToggleSleep() error {
	// check if toggling is possible
	if p.Stage == Egg {
		return errors.New("is an egg")
	}

	if !p.IsAsleep && p.Energy == MAX {
		return errors.New("is awake with too much energy")
	}

	// toggle sleep
	p.IsAsleep = !p.IsAsleep
	return nil
}

// clampStats ensures all pet stats stay between 0 and MAX
func (p *Pet) clampStats() {
	// clamp ensures a float32 is between its lower and upper bounds
	clamp := func(val, lower, upper float32) float32 {
		return max(lower, min(val, upper))
	}

	p.Fullness = clamp(p.Fullness, 0, MAX)
	p.Happiness = clamp(p.Happiness, 0, MAX)
	p.Energy = clamp(p.Energy, 0, MAX)
	p.Hygiene = clamp(p.Hygiene, 0, MAX)
}
