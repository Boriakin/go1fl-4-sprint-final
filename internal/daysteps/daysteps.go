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

var ErrInvalidInput = errors.New("invalid input")

func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, ErrInvalidInput
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, ErrInvalidInput
	}

	t, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, err
	}
	if t <= 0 {
		return 0, 0, ErrInvalidInput
	}

	return steps, t, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, t, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, t)
	if err != nil {
		log.Println(err)
		return ""
	}

	distanceInKm := float64(steps) * stepLength / mInKm

	info := fmt.Sprintf("Количество шагов: %d.\n"+
		"Дистанция составила %.2f км.\n"+
		"Вы сожгли %.2f ккал.\n",
		steps, distanceInKm, calories)

	return info
}
