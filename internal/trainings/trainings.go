package trainings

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
		"Тип тренировки: %s\n" +
		"Длительность: %.2f ч.\n" +
		"Дистанция: %.2f км.\n" +
		"Скорость: %.2f км/ч\n" +
		"Сожгли калорий: %.2f\n"

	walkingType = "Ходьба"
	runningType = "Бег"
)

var (
	errDuration = errors.New("the duration must be greater than 0")
	errSteps    = errors.New("the number of steps must be greater than 0")
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse принимает строку с данными формата "3456,Ходьба,3h00m"
// Записываем в стуктуру Training и возвращаем ошибку.
func (t *Training) Parse(datastring string) (err error) {

	parts := strings.Split(datastring, ",")
	// parts длинна должена быть равна 3.
	if len(parts) != 3 {
		return errors.New("the length of datastring must be equal to 3")
	}

	steps, err := strconv.Atoi(parts[0]) // Шаги
	if err != nil {
		return err
	}
	// parts[0] количество шагов должно быть больше 0
	if steps <= 0 {
		return errSteps
	}
	t.Steps = steps

	t.TrainingType = parts[1]

	duration, err := time.ParseDuration(parts[2]) // Время
	if err != nil {
		return err
	}
	// parts[2] время должно быть больше 0
	if duration <= 0 {
		return errDuration
	}
	t.Duration = duration

	return nil
}

// Метод формирует и возвращает строку с данными о тренировке
func (t Training) ActionInfo() (string, error) {

	distns := spentenergy.Distance(t.Steps, t.Height)

	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var (
		calories float64
		err      error
	)
	switch t.TrainingType {
	case runningType:
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case walkingType:
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf(messageTemplate,
		t.TrainingType,
		t.Duration.Hours(),
		distns,
		speed,
		calories,
	)

	return info, nil
}
