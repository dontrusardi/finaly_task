package spentcalories

import (
	"errors"
	"fmt"
	"log"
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
	boxSlice := strings.Split(data, ",")
	if len(boxSlice) < 3 {
		return 0, "", 0, errors.New("недостаточно данных для парсинга")
	}
	if len(boxSlice) > 3 {
		return 0, "", 0, errors.New("перебор: ошибка данных")
	}
	numOfSteps, err := strconv.Atoi(boxSlice[0])
	if err != nil {
		return 0, "", 0, errors.New("некорректное значение для numOfSteps" + boxSlice[0])
	}
	if numOfSteps <= 0 {
		return 0, "", 0, errors.New("количество шагов не может быть отрицательным и равняться нулю")
	}
	convertDuration, err := time.ParseDuration(boxSlice[2])
	if err != nil {
		return 0, "", 0, errors.New("некорректное значение продолжительности: ")
	}
	if convertDuration <= 0 {
		return 0, "", 0, errors.New("продолжительность должна быть больше нуля")
	}
	typeAction := boxSlice[1]
	if typeAction != "Бег" && typeAction != "Ходьба"{
		return 0, "", 0, errors.New("неизвестный тип тренировки")
	}

	return numOfSteps, typeAction, convertDuration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	strideLength := height * stepLengthCoefficient
	interval := float64(steps) * strideLength
	disKM := interval / mInKm
	return disKM
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	newDistance := distance(steps, height)
	avgSpeed := newDistance / duration.Hours()
	return avgSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	numSteps, typeeAtcion, duratioN, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	if numSteps <= 0 {
		err := errors.New("количество шагов не может быть отрицательным и равняться нулю")
		log.Println(err)
	}
	if typeeAtcion != "Бег" && typeeAtcion != "Ходьба" {
		err := errors.New("неизвестный тип активности")
		log.Println(err)
	}
	if duratioN <= 0 {
		err := errors.New("продолжительность должна быть больше нуля")
		log.Println(err)
	}
	
	switch typeeAtcion {
	case "Бег":
		runDistance := distance(numSteps, height)
		meanSpeedRun := meanSpeed(numSteps, height,duratioN)
		spentCalorieRun, err := RunningSpentCalories(numSteps, weight, height, duratioN)
		if err != nil{
			return "", err
		}
		duratioN := duratioN.Hours()
		outputRun := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeeAtcion, duratioN, runDistance, meanSpeedRun, spentCalorieRun)
		return outputRun, nil
	case "Ходьба":
		walkDistance := distance(numSteps, height)
		meanSpeedWalk := meanSpeed(numSteps, height,duratioN)
		spentCalorieWalk, err := WalkingSpentCalories(numSteps, weight, height, duratioN)
		if err != nil{
			return "", err
		}
		duratioN := duratioN.Hours()
		outputWalk := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeeAtcion, duratioN, walkDistance, meanSpeedWalk,spentCalorieWalk)
		return outputWalk, nil
	default:
		err := errors.New("неизвестный тип тренировки")
		return "", err
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("количество шагов не может быть отрицательным и равняться нулю")
	}
	if weight <= 0 {
		return 0, errors.New("Вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}
	midSpeed := meanSpeed(steps,height,duration)
	duratInMin := duration.Minutes()
	spentCaloriesRun := (weight * midSpeed * duratInMin) / minInH
	return spentCaloriesRun, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("количество шагов не может быть отрицательным и равняться нулю")
	}
	if weight <= 0 {
		return 0, errors.New("Вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}
	midleSpeed := meanSpeed(steps, height, duration)
	duratioInMin := duration.Minutes()
	intervalSpentCalories := (weight * midleSpeed * duratioInMin) / minInH
	spentCaloriesWalk := intervalSpentCalories * walkingCaloriesCoefficient

	return spentCaloriesWalk, nil
}
