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
	stepErr                    = "the step count data is incorrect"
	weightErr                  = "the weight data is incorrect"
	heightErr                  = "the height data is incorrect"
	durationErr                = "the duration data is incorrect"
)

// WalkingSpentCalories принимает количество шагов, вес и рост пользователя, продолжительность активности,
// возвращает два значения: количество калорий, потраченных при ходьбе и ошибку.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New(stepErr)
	}

	if weight <= 0 {
		return 0, errors.New(weightErr)
	}

	if height <= 0 {
		return 0, errors.New(heightErr)
	}

	if duration <= 0 {
		return 0, errors.New(durationErr)
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return ((weight * meanSpeed * durationInMinutes) / minInH) * walkingCaloriesCoefficient, nil
}

// RunningSpentCalories принимает количество шагов, вес и рост пользователя, продолжительность активности,
// возвращает два значения: количество калорий, потраченных при беге и ошибку.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New(stepErr)
	}

	if weight <= 0 {
		return 0, errors.New(weightErr)
	}

	if height <= 0 {
		return 0, errors.New(heightErr)
	}

	if duration <= 0 {
		return 0, errors.New(durationErr)
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

// MeanSpeed принимает количество шагов, рост пользователя и продолжительность активности
// возвращает среднюю скорость.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}

	hours := duration.Hours()
	distance := Distance(steps, height)
	return distance / hours
}

// Distance принимает количество шагов и рост пользователя в метрах,
// возвращает дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	stepLengt := height * stepLengthCoefficient
	distance := (stepLengt * float64(steps)) / mInKm
	return distance
}
