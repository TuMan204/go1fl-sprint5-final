package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	dataSplitted := strings.Split(datastring, ",")
	if len(dataSplitted) != 2 {
		return personaldata.ErrWrongInputData
	}

	steps, err := strconv.Atoi(dataSplitted[0])
	if err != nil {
		return err
	}

	duration, err := time.ParseDuration(dataSplitted[1])
	if err != nil {
		return err
	}

	if steps <= 0 || duration <= 0 {
		return personaldata.ErrValLessOrEqualZero
	}

	ds.Steps = steps
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	actionInfo := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, spentCalories)

	return actionInfo, nil
}
