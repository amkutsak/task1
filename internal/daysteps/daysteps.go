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
		return 0, 0, errors.New("Строка неверного вида")
	}
	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return 0, 0, errors.New("Количество шагов не определено")
	}
	if steps <= 0 {
		return 0, 0, errors.New("Количество шагов должно быть больше нуля")
	}

	durWalk, err := time.ParseDuration(slice[1])
	if err != nil {
		return 0, 0, errors.New("Время прогулки не определено")
	}
	if durWalk <= 0 {
		return 0, 0, errors.New("Время прогулки должно быть больше нуля")
	}
	return steps, durWalk, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, durWalk, err := parsePackage(data)
	if err != nil {
		log.Printf("Ошибка при парсинге данных: %v\n", err)
		return ""
	}
	// if steps <= 0 {
	// 	fmt.Println(errors.New("Количество шагов не может быть меньше 0"))
	// 	return ""
	// }
	distanse := (stepLength * float64(steps)) / mInKm
	calory, err := spentcalories.WalkingSpentCalories(steps, weight, height, durWalk)
	if err != nil {
		log.Printf("Ошибка при получении данных: %v\n", err)
		return ""
	}
	if calory <= 0 {
		log.Println(errors.New("Количество сожженных калорий не может быть меньше 0"))
		return ""
	}
	str := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanse, calory)
	return str

}
