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

var (
	errHeight   = errors.New("the height must be greater than 0")
	errWeight   = errors.New("the weight must be greater than 0")
	errDuration = errors.New("the duration must be greater than 0")
	errSteps    = errors.New("the number of steps must be greater than 0")
)

// Возвращает два значения "количество калорий" и ошибку
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// steps количество шагов должно быть больше 0
	if steps <= 0 {
		return 0, errSteps
	}

	// duration продолжительность больше 0
	if duration <= 0 {
		return 0, errDuration
	}

	// weight продолжительность больше 0
	if weight <= 0 {
		return 0, errWeight
	}

	// height продолжительность больше 0
	if height <= 0 {
		return 0, errHeight
	}

	awerageSpeed := MeanSpeed(steps, height, duration)

	calories := (weight * awerageSpeed * duration.Minutes()) / minInH

	return calories * walkingCaloriesCoefficient, nil
}

// Возвращает два значения "количество калорий" и ошибку
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// steps количество шагов должно быть больше 0
	if steps <= 0 {
		return 0, errSteps
	}

	// duration продолжительность больше 0
	if duration <= 0 {
		return 0, errDuration
	}

	// weight продолжительность больше 0
	if weight <= 0 {
		return 0, errWeight
	}

	// height продолжительность больше 0
	if height <= 0 {
		return 0, errHeight
	}

	awerageSpeed := MeanSpeed(steps, height, duration)

	calories := (weight * awerageSpeed * duration.Minutes()) / minInH

	return calories, nil
}

// Возвращает среднюю скорость
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// duration продолжительность больше 0
	if duration <= 0 {
		return 0
	}
	// steps неможет быть меньше 0
	if steps < 0 {
		return 0
	}

	distanceWalking := Distance(steps, height)

	awerageSpeed := distanceWalking / duration.Hours()

	return awerageSpeed
}

// Возвращает дистанцию в километрах
func Distance(steps int, height float64) float64 {
	// steps неможет быть меньше 0
	if steps < 0 {
		return 0
	}

	stepLength := height * stepLengthCoefficient

	distanceWalking := (stepLength * float64(steps)) / mInKm

	return distanceWalking
}
