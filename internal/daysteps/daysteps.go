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

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

var IncorrectDataFormatError = errors.New("Incorrect data format")
var NonPositiveStepsCountError = errors.New("Non positive steps count")
var NonPositiveDurationError = errors.New("Non positive duration")
var IncorrectDistanceError = errors.New("Incorrect distance")

// Parses string like "678,0h50m"
func (ds *DaySteps) Parse(datastring string) (err error) {
	var dataSlice = strings.Split(datastring, ",")
	if len(dataSlice) != 2 {
		return IncorrectDataFormatError
	}

	var steps, errorSteps = strconv.Atoi(dataSlice[0])
	if errorSteps != nil {
		return errorSteps
	}
	if steps <= 0 {
		return NonPositiveStepsCountError
	}

	var duration, durationSteps = time.ParseDuration(dataSlice[1])
	if durationSteps != nil {
		return durationSteps
	}
	if duration.Nanoseconds() <= 0 {
		return NonPositiveDurationError
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	var distance = spentenergy.Distance(ds.Steps, ds.Personal.Height)

	var calories, caloriesError = spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if caloriesError != nil {
		return "", caloriesError
	}

	if distance <= 0.0 {
		return "", IncorrectDistanceError
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
