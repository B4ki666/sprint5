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

const (
	stepErr     = "the step count data is incorrect"
	durationErr = "the duration data is incorrect"
)

// Training представляет информацию о количестве шагов, типу тренировки, ее продолжительности и нформацию о пользователе.
type Training struct {
	Steps                 int
	TrainingType          string
	Duration              time.Duration
	personaldata.Personal //поле представляет информацию о пользователе фитнес-трекера
}

// Parse принимает строку данных, содержащую количество шагов, тип тренировки и продолжительность времени,
// делит строку на значения и преобразует каждое значение в соответствующий тип данных, сохраняет их в поля структуры Training,
// если данные некорректны или не могут быть разобраны, возвращает ошибку.
func (t *Training) Parse(datastring string) (err error) {
	stepsAndTime := strings.Split(datastring, ",")
	if len(stepsAndTime) != 3 {
		return fmt.Errorf("slice len should be 2, but was %d", len(stepsAndTime))
	}

	steps, err := strconv.Atoi(stepsAndTime[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}

	if steps <= 0 {
		return errors.New(stepErr)
	}

	t.Steps = steps
	t.TrainingType = stepsAndTime[1]

	walkDuration, err := time.ParseDuration(stepsAndTime[2])
	if err != nil {
		return fmt.Errorf("duration conversion error: %w", err)
	}
	if walkDuration <= 0 {
		return errors.New(durationErr)
	}
	t.Duration = walkDuration

	return nil
}

// ActionInfo метод берет данные из структуры Training, формирует и возвращает строку с данными о тренировке, исходя из того, какой тип тренировки был указан,
// если данные некорректны, возвращает пустую строку и ошибку.
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	var (
		calories float64
		err      error
	)

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}
	hoursDuration := t.Duration.Hours()
	return fmt.Sprintf("Тип тренировки: %s\n"+
		"Длительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n",
		t.TrainingType, hoursDuration, distance, meanSpeed, calories), nil

}
