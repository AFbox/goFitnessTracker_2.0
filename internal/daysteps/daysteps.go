package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Литерал сообщения
const (
	messageTemplate = "" +
		"Количество шагов: %d.\n" +
		"Дистанция составила %.2f км.\n" +
		"Вы сожгли %.2f ккал.\n"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse принимает строку с данными "678,0h50m"
// записывает данные в соответствующие поля структуры DaySteps и возвращает ошибку.
func (ds *DaySteps) Parse(datastring string) (err error) {

	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("the length of datastring must be equal to 2")
	}

	steps, err := strconv.Atoi(parts[0]) // Шаги
	if err != nil {
		return err
	}
	// parts[0] количество шагов должно быть больше 0
	if steps <= 0 {
		return errors.New("the number of steps must be greater than 0")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1]) // Время
	if err != nil {
		return err
	}
	// parts[1] время должно быть больше 0
	if duration <= 0 {
		return errors.New("time must be greater than 0")
	}
	ds.Duration = duration

	return nil
}

// Метод формирует и возвращает строку с данными о прогулке.
func (ds DaySteps) ActionInfo() (string, error) {

	distns := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf(messageTemplate,
		ds.Steps,
		distns,
		calories,
	)

	return info, nil
}
