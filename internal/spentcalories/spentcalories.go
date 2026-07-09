package spentcalories

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	slice := strings.Split(data, ",")
	if len(slice) != 3 {
		return 0, "", 0, errors.New("Строка неверного формата")
	}
	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return 0, "", 0, errors.New("Шаги неверного формата")
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("Количество шагов должно быть больше нуля")
	}

	durWalk, err := time.ParseDuration(slice[2])
	if err != nil {
		return 0, "", 0, errors.New("Время неверного формата")
	}
	if durWalk <= 0 {
		return 0, "", 0, errors.New("Время прогулки должно быть больше нуля")
	}
	return steps, slice[1], durWalk, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepsLenght := height * stepLengthCoefficient
	return stepsLenght * float64(steps) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	km := distance(steps, height)
	return km / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, typeSport, duration, err := parseTraining(data)
	var calory float64
	if err != nil {
		// log.Println(err)
		return "", err
	}
	switch typeSport {
	case "Ходьба":
		calory, err = WalkingSpentCalories(steps, weight, height, duration)
	case "Бег":
		calory, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		// log.Println(err)
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		// log.Println(err)
		return "", err
	}
	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	str := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeSport, duration.Hours(), dist, speed, calory)
	return str, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0, errors.New("Неверные параметры")
	}
	speed := meanSpeed(steps, height, duration)
	return (weight * speed * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0, errors.New("Неверные параметры")
	}
	speed := meanSpeed(steps, height, duration)
	return ((weight * speed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient, nil
}
