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

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	Personal     personaldata.Personal
}

var IncorrectDataFormatError = errors.New("Incorrect data format")
var NonPositiveStepsCountError = errors.New("Non positive steps count")
var NonPositiveDurationError = errors.New("Non positive duration")
var UnrecognizedActivitiesError = errors.New("Unrecognized activity (неизвестный тип тренировки)")
var IncorrectDistanceError = errors.New("Incorrect distance")

// Parses string like "3456,Ходьба,3h00m"
func (t *Training) Parse(datastring string) (err error) {
	var dataSlice = strings.Split(datastring, ",")
	if len(dataSlice) != 3 {
		return IncorrectDataFormatError
	}

	var steps, errorSteps = strconv.Atoi(dataSlice[0])
	if errorSteps != nil {
		return errorSteps
	}
	if steps <= 0 {
		return NonPositiveStepsCountError
	}

	var duration, durationSteps = time.ParseDuration(dataSlice[2])
	if durationSteps != nil {
		return durationSteps
	}
	if duration.Nanoseconds() <= 0 {
		return NonPositiveDurationError
	}

	t.Steps = steps
	t.TrainingType = dataSlice[1]
	t.Duration = duration

	return nil
}

// Returns training info data in form of easy-to-read-for-a-human string
func (t Training) ActionInfo() (string, error) {
	var distance = spentenergy.Distance(t.Steps, t.Personal.Height)
	var meanSpeed = spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	var activity = t.TrainingType
	var calories float64

	switch activity {
	case "Бег":
		var c, caloriesError = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if caloriesError != nil {
			return "", caloriesError
		}
		calories = c
	case "Ходьба":
		var c, caloriesError = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if caloriesError != nil {
			return "", caloriesError
		}
		calories = c
	default:
		return "", UnrecognizedActivitiesError
	}

	if distance <= 0.0 {
		return "", IncorrectDistanceError
	}

	if t.Duration.Nanoseconds() < 0 {
		return "", NonPositiveDurationError
	}
	var durationHours = t.Duration.Hours()

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, durationHours, distance, meanSpeed, calories), nil
}
