package pokecalc

import (
	"math/rand"
)

const (
	MIN_BASE_XP = 36
	MAX_BASE_XP = 608
)

func clamp(value, min, max float64) float64 {
	if min > value {
		return min
	}

	if value > max {
		return max
	}

	return value
}

func CalculateCatch(base_xp int) bool {
	normalizedVal := 1 - (float64(base_xp - MIN_BASE_XP) / float64(MAX_BASE_XP - MIN_BASE_XP))
	catchChance := clamp(normalizedVal, 0.05, 0.95)
	caught := rand.Float64() < catchChance

	return caught
}