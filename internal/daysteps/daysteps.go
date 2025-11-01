package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	slice := strings.Split(data, ",")
	if len(slice) != 2 {
		return 0, 0, errors.New("некорректная длина слайса")
	}
	numberOfSteps, err := strconv.Atoi(slice[0])
	if err != nil {
		return 0, 0, errors.New("некорректное значение для numberOfSteps: " + slice[0])
	}
	if numberOfSteps <= 0 {
		return 0, 0, errors.New("шаги не могут быть отрицательными и нулевыми")
	}
	duration, err := time.ParseDuration(slice[1])
	if err != nil {
		return 0, 0, errors.New("некорректное значение продолжительности: ")
	}
	if duration <= 0 {
		return 0, 0, errors.New("продолжительность должна быть положительной")

	}
	return numberOfSteps, duration, nil 
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	countSteps, countDuration, err := parsePackage(data)
	if err != nil {
		log.Println("Ошибка при пасинге данных", err)
		return ""
	}
	if countSteps <= 0 {
		return ""
	}
	distanceInMeter := float64(countSteps) * stepLength
	convertDistanceInKm := distanceInMeter / mInKm 
	countCalories, err := spentcalories.WalkingSpentCalories(countSteps, weight,height,countDuration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", countSteps, convertDistanceInKm, countCalories)
}
