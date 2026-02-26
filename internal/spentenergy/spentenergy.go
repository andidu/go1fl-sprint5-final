package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

var NonPositiveStepsCountError = errors.New("Non positive steps count")
var NonPositiveDurationError = errors.New("Non positive duration")
var NonPositiveWeightError = errors.New("Non positive weight")
var NonPositiveHeightError = errors.New("Non positive height")

// Returns burned calories count for walking
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration.Nanoseconds() <= 0 {
		return 0.0, NonPositiveDurationError
	}
	if steps <= 0 {
		return 0.0, NonPositiveStepsCountError
	}
	if weight <= 0.0 {
		return 0.0, NonPositiveWeightError
	}
	if height <= 0.0 {
		return 0.0, NonPositiveHeightError
	}

	var speed = MeanSpeed(steps, height, duration)
	var minutes = duration.Minutes()
	return weight * speed * minutes * walkingCaloriesCoefficient / minInH, nil
}

// Returns burned calories count for running
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration.Nanoseconds() <= 0 {
		return 0.0, NonPositiveDurationError
	}
	if steps <= 0 {
		return 0.0, NonPositiveStepsCountError
	}
	if weight <= 0 {
		return 0.0, NonPositiveWeightError
	}
	if height <= 0 {
		return 0.0, NonPositiveHeightError
	}

	var speed = MeanSpeed(steps, height, duration)
	var minutes = duration.Minutes()
	return weight * speed * minutes / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	var hours = duration.Hours()
	if hours <= 0 {
		return 0.0
	}
	return Distance(steps, height) / hours
}

func Distance(steps int, height float64) float64 {
	var stepLength = height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}
