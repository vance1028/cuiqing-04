// Package force holds the forcing schedule: the temperature, the lamps and the
// shelf a tray sits on, day by day and hour by hour.
//
// The schedule proper runs from day 1 to day 11, but the two days of lighting that
// come before it are part of it too and are counted backwards from its start: the
// last hour before day 1 is hour -1. Both the lighting day and the shelf rotation
// repeat, so a position is worked out with a remainder, and Go's remainder keeps the
// sign of its left operand: a negative hour has to be brought back into range before
// it is used, or it lands outside the cycle.
package force

import (
	"cuiqing/internal/errs"
	"cuiqing/internal/model"
)

// PrepHours is how many hours of lighting come before day 1 of the schedule.
const PrepHours = 2 * model.HoursPerDay

// Cycle returns the lighting day: the lamps are on for the first LightHours hours
// and off for the rest.
func Cycle() []model.Light {
	out := make([]model.Light, model.HoursPerDay)
	for hour := range out {
		if hour < model.LightHours {
			out[hour] = model.LightOn
		} else {
			out[hour] = model.LightOff
		}
	}
	return out
}

// wrap brings n back into the range [0, span) the way a repeating cycle needs.
//
// Go's remainder keeps the sign of its left operand, so -1 % 24 is -1 and not 23.
// Every position on a cycle goes through here.
func wrap(n, span int) int {
	if span <= 0 {
		return 0
	}
	at := n % span
	if at < 0 {
		at += span
	}
	return at
}

// LightAt says whether the lamps are on at an hour of the schedule.
//
// The hour is counted from the start of day 1, so the hours of the two preparation
// days are negative.
func LightAt(hourOffset int) model.Light {
	return Cycle()[wrap(hourOffset, model.HoursPerDay)]
}

// HourOfDay returns which hour of the lighting day an hour of the schedule falls on.
func HourOfDay(hourOffset int) int {
	return wrap(hourOffset, model.HoursPerDay)
}

// ShelfAt returns which shelf a tray sits on on a day of the schedule.
//
// Trays move up one shelf every day and come back round to the first, so the shelf
// is a position on a cycle too. Shelves are numbered from one.
func ShelfAt(dayOffset int) int {
	return wrap(dayOffset, model.Shelves) + 1
}

// LightHoursIn returns how many of the hours in [from, to) the lamps are on.
func LightHoursIn(from, to int) int {
	if to <= from {
		return 0
	}
	lit := 0
	for hour := from; hour < to; hour++ {
		if LightAt(hour) == model.LightOn {
			lit++
		}
	}
	return lit
}

// Step is one day of the forcing schedule.
type Step struct {
	// Day is which day of the schedule this is; the preparation days are negative.
	Day int `json:"day"`
	// Stage names the stage the day belongs to.
	Stage model.Stage `json:"stage"`
	// StageLabel is the label the log prints for that stage.
	StageLabel string `json:"stage_label"`
	// TargetTempDeci is the temperature the room is held at, in tenths of a degree.
	TargetTempDeci int `json:"target_temp_deci"`
	// TargetTempLabel renders that temperature the way the log prints it.
	TargetTempLabel string `json:"target_temp_label"`
	// TargetHumidity is the humidity the room is held at, in whole percent.
	TargetHumidity int `json:"target_humidity"`
	// Shelf is which shelf the trays sit on that day.
	Shelf int `json:"shelf"`
	// LitHours is how many hours of that day the lamps are on.
	LitHours int `json:"lit_hours"`
}

// StageOf returns the stage a day of the schedule belongs to.
func StageOf(day int) model.Stage {
	switch {
	case day < 1:
		return model.StagePrep
	case day <= 5:
		return model.StageEarly
	case day <= 9:
		return model.StageLate
	default:
		return model.StageGreen
	}
}

// TargetTempOf returns the temperature a day of the schedule is held at, in tenths
// of a degree.
func TargetTempOf(day int) int {
	switch StageOf(day) {
	case model.StagePrep:
		return 225
	case model.StageEarly:
		return 228
	case model.StageLate:
		return 252
	default:
		return 258
	}
}

// TargetHumidityOf returns the humidity a day of the schedule is held at, in whole
// percent.
func TargetHumidityOf(day int) int {
	switch StageOf(day) {
	case model.StagePrep:
		return 78
	case model.StageEarly:
		return 80
	case model.StageLate:
		return 82
	default:
		return 84
	}
}

// StepOf builds the schedule of one day.
func StepOf(day int) Step {
	stage := StageOf(day)
	temp := TargetTempOf(day)
	from := (day - 1) * model.HoursPerDay
	return Step{
		Day:             day,
		Stage:           stage,
		StageLabel:      model.StageLabel(stage),
		TargetTempDeci:  temp,
		TargetTempLabel: model.DeciLabel(temp),
		TargetHumidity:  TargetHumidityOf(day),
		Shelf:           ShelfAt(day),
		LitHours:        LightHoursIn(from, from+model.HoursPerDay),
	}
}

// Schedule returns the whole schedule, the two preparation days first.
//
// The preparation days are day -2 and day -1; there is no day 0.
func Schedule() []Step {
	out := make([]Step, 0, model.ForceDays+2)
	for day := -2; day <= model.ForceDays; day++ {
		if day == 0 {
			continue
		}
		out = append(out, StepOf(day))
	}
	return out
}

// StepAt returns the schedule of one day, refusing a day that is not on it.
func StepAt(day int) (Step, error) {
	if day == 0 {
		return Step{}, errs.New(errs.CodeBadRequest, "day 0 is not on the schedule")
	}
	if day < -2 || day > model.ForceDays {
		return Step{}, errs.New(errs.CodeBadRequest, "day %d is not on the schedule", day)
	}
	return StepOf(day), nil
}

// Off returns how far a room sits from what a day of the schedule asks for, in
// tenths of a degree; a positive number means the room is too warm.
func Off(day int, room model.Room) int {
	return room.TempDeci - TargetTempOf(day)
}

// OnTarget reports whether a room is close enough to what a day asks for.
//
// Half a degree either way is close enough.
func OnTarget(day int, room model.Room) bool {
	off := Off(day, room)
	if off < 0 {
		off = -off
	}
	return off <= 5
}
