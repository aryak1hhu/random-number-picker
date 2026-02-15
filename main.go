package main

import (
	"fmt"
	"math/rand"
	"time"
)

// RandomNumberGenerator generates random numbers within a given range
type RandomNumberGenerator struct {
	seed int64
}

// NewRandomNumberGenerator creates a new instance with a seed
func NewRandomNumberGenerator(seed int64) *RandomNumberGenerator {
	return &RandomNumberGenerator{seed: seed}
}

// GenerateRandomInRange generates a random number between min and max (inclusive)
func (rng *RandomNumberGenerator) GenerateRandomInRange(min, max int) int {
	if min > max {
		min, max = max, min
	}
	source := rand.NewSource(rng.seed + int64(time.Now().UnixNano()))
	r := rand.New(source)
	return min + r.Intn(max-min+1)
}

// GenerateMultipleRandom generates multiple random numbers within a range
func (rng *RandomNumberGenerator) GenerateMultipleRandom(min, max, count int) []int {
	if min > max {
		min, max = max, min
	}
	results := make([]int, count)
	source := rand.NewSource(rng.seed + int64(time.Now().UnixNano()))
	r := rand.New(source)
	for i := 0; i < count; i++ {
		results[i] = min + r.Intn(max-min+1)
	}
	return results
}

// GenerateRandomFloat generates a random float between 0 and 1
func (rng *RandomNumberGenerator) GenerateRandomFloat() float64 {
	source := rand.NewSource(rng.seed + int64(time.Now().UnixNano()))
	r := rand.New(source)
	return r.Float64()
}

func main() {
	var min, max, count int

	fmt.Println("=== Random Number Generator ===")
	
	// Get input from user
	fmt.Print("Enter minimum value: ")
	fmt.Scanln(&min)
	
	fmt.Print("Enter maximum value: ")
	fmt.Scanln(&max)
	
	fmt.Print("Enter count of numbers to generate: ")
	fmt.Scanln(&count)

	// Create a random number generator with current time as seed
	rng := NewRandomNumberGenerator(time.Now().UnixNano())

	// Generate single random number
	fmt.Printf("\nSingle random number between %d and %d: %d\n", min, max, rng.GenerateRandomInRange(min, max))

	// Generate multiple random numbers
	fmt.Printf("\n%d random numbers between %d and %d:\n", count, min, max)
	numbers := rng.GenerateMultipleRandom(min, max, count)
	fmt.Println(numbers)

	// Generate random float
	fmt.Printf("\nRandom float (0-1): %.6f\n", rng.GenerateRandomFloat())
}