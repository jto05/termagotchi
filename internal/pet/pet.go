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
	MAX                  = 100
	GOOD_MIN_THRESHOLD   = 30
	HUNGRY_THRESHOLD     = 90
	PLAY_THRESHOLD       = 10
	BABY_THRESHOLD_MINS  = 5
	CHILD_THRESHOLD_MINS = 120 // 2 hours
	ADULT_THRESHOLD_MINS = 240 // 4 hours
)

// stages
const (
	Egg Stage = iota
	Baby
	Child
	Adult
)

// Pet is how pet stats and values are stored.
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

func New(name string) Pet {
	return Pet{
		Name:        name,
		Stage:       Egg,
		Form:        "unknown", // NOTE: idk what to default for nwo
		Fullness:    80,
		Happiness:   100,
		Energy:      100,
		Hygiene:     100,
		IsAsleep:    false,
		AgeMinutes:  0,
		GoodMinutes: 0,
		LastUpdated: time.Now(),
	}
}

// Step is called when one minute of time has elapsed. It ages the pet, evolves it when thresholds
// are met, and updates its stats and sleeping state.
func (p *Pet) step() {
	// age and check if stage thresholds met
	p.AgeMinutes += 1

	// is an egg and can hatch
	if p.Stage == Egg && p.AgeMinutes >= BABY_THRESHOLD_MINS {
		p.Stage = Baby
		return // stop early if hatched
	}

	// set stats based on sleepnig state
	if p.IsAsleep {
		p.Fullness += -2
		p.Happiness += -1.5
		p.Energy += 12
		p.Hygiene += -1
		p.clampStats()
	} else {
		p.Fullness += -4
		p.Happiness += -3
		p.Energy += -4
		p.Hygiene += -2
		p.clampStats()
	}

	// toggle sleep if low energy
	if !p.IsAsleep && p.Energy == 0 {
		p.ToggleSleep()
	} else if p.IsAsleep && p.Energy == MAX {
		p.ToggleSleep()
	}

	// count good minute if all stats are above 30
	if p.Fullness >= GOOD_MIN_THRESHOLD &&
		p.Energy >= GOOD_MIN_THRESHOLD &&
		p.Hygiene >= GOOD_MIN_THRESHOLD &&
		p.Happiness >= GOOD_MIN_THRESHOLD {
		p.GoodMinutes += 1
	}

	// check if can evolve
	if p.Stage == Baby && p.AgeMinutes >= CHILD_THRESHOLD_MINS {
		p.Stage = Child
	} else if p.Stage == Child && p.AgeMinutes >= ADULT_THRESHOLD_MINS {
		// check what form pet should take after evolution
		// TODO: figure out how to evolve
		// care := p.GoodMinutes / (p.AgeMinutes - BABY_THRESHOLD_MINS) // ratio of good minutes to minutes since hatched
	}
}

// Advance takes the current time, compares it to the last updated time of the pet,
// and then steps the pet for the amount of time in minutes it has elapsed
func (p *Pet) Advance(now time.Time) {
	now = now.Round(0) // ensures system sleep does not interfere with clock

	// step for every minute of time passed since last updated
	for now.Sub(p.LastUpdated) >= time.Minute {
		p.step()
		p.LastUpdated = p.LastUpdated.Add(time.Minute)
	}
}

// Feed checks if feeding is possible, then updates its fullness, hygiene and happiness.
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

// Clean checks if cleaning is possible, then sets its hygiene to MAX.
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
	p.clampStats() // NOTE: prob unecessary
	return nil
}

// Played takes a boolean, checks if playing is possible, then if the game is won,
// updates its happiness, energy, and fullness.
func (p *Pet) Played(won bool) error {
	// TODO: haven't figured out if this is how i want minigames to be called?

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

// ToggleSleep checks if sleeping is possible, then switches between
// asleep or awake.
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
