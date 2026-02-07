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

const (
	stepErr     = "the step count data is incorrect"
	durationErr = "the duration data is incorrect"
)

// DaySteps представляет информацию о количестве шагов, ее продолжительности и нформацию о пользователе.
type DaySteps struct {
	Steps                 int
	Duration              time.Duration
	personaldata.Personal //поле представляет информацию о пользователе фитнес-трекера
}

// Parse принимает строку данных, содержащую количество шагов и продолжительность времени,
// делит строку и преобразует каждое значение в соответствующий тип данных и сохраняет их в поля структуры DaySteps,
// если данные некорректны или не могут быть разобраны, возвращает ошибку.
func (ds *DaySteps) Parse(datastring string) (err error) {
	stepsAndTime := strings.Split(datastring, ",")
	if len(stepsAndTime) != 2 {
		return fmt.Errorf("slice len should be 2, but was %d", len(stepsAndTime))
	}

	steps, err := strconv.Atoi(stepsAndTime[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	if steps <= 0 {
		return errors.New(stepErr)
	}

	ds.Steps = steps

	walkDuration, err := time.ParseDuration(stepsAndTime[1])
	if err != nil {
		return fmt.Errorf("duration conversion error: %w", err)
	}
	if walkDuration <= 0 {
		return errors.New(durationErr)
	}
	ds.Duration = walkDuration

	return nil
}

// ActionInfo метод берет данные из структуры DaySteps, формирует и возвращает строку с данными о тренировке, исходя из того, какой тип тренировки был указан,
// если данные некорректны, возвращает пустую строку и ошибку.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\n"+
		"Дистанция составила %.2f км.\n"+
		"Вы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories), nil
}
