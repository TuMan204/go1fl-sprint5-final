package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	dataSplitted := strings.Split(datastring, ",")
	if len(dataSplitted) != 3 {
		return personaldata.ErrWrongInputData
	}

	steps, err := strconv.Atoi(dataSplitted[0])
	if err != nil {
		return err
	}

	training := dataSplitted[1]

	duration, err := time.ParseDuration(dataSplitted[2])
	if err != nil {
		return err
	}

	if steps <= 0 || duration <= 0 {
		return personaldata.ErrValLessOrEqualZero
	}

	t.Steps = steps
	t.TrainingType = training
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var (
		distance      float64
		meanSpeed     float64
		spentCalories float64
		err           error
	)

	switch t.TrainingType {
	case "Бег":
		distance, meanSpeed, spentCalories, err = calcTrainingParameters(t.Steps, t.Weight, t.Height, t.Duration, spentenergy.RunningSpentCalories)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		distance, meanSpeed, spentCalories, err = calcTrainingParameters(t.Steps, t.Weight, t.Height, t.Duration, spentenergy.WalkingSpentCalories)
		if err != nil {
			return "", err
		}
	default:
		return "", personaldata.ErrWrongTrainingType
	}

	actionInfo := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, spentCalories)

	return actionInfo, nil
}

// calcTrainingParameters - вспомогательная функция для расчета параметров тренировок
func calcTrainingParameters(steps int, weight, height float64, duration time.Duration, calcSpentCalories func(int, float64, float64, time.Duration) (float64, error)) (float64, float64, float64, error) {
	distance := spentenergy.Distance(steps, height)
	meanSpeed := spentenergy.MeanSpeed(steps, height, duration)
	spentCalories, err := calcSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, 0, 0, err
	}
	return distance, meanSpeed, spentCalories, nil
}
