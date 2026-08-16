package force_test

import (
	"testing"

	"cuiqing/internal/force"
	"cuiqing/internal/model"
)

// The lighting day and the shelf rotation both repeat, and the two preparation days
// of the schedule are counted backwards from its start, so a position on either
// cycle can be asked for with a negative number. These tests pin down what has to
// come back for those.

func TestCyclePositionsOfTheLightingDay(t *testing.T) {
	cycle := force.Cycle()
	if len(cycle) != model.HoursPerDay {
		t.Fatalf("the lighting day has %d hour(s), want %d", len(cycle), model.HoursPerDay)
	}
	lit := 0
	for _, one := range cycle {
		if one == model.LightOn {
			lit++
		}
	}
	if lit != model.LightHours {
		t.Errorf("the lamps are on for %d hour(s), want %d", lit, model.LightHours)
	}
	if cycle[0] != model.LightOn || cycle[model.LightHours-1] != model.LightOn {
		t.Errorf("the lit stretch runs %v..%v", cycle[0], cycle[model.LightHours-1])
	}
	if cycle[model.LightHours] != model.LightOff ||
		cycle[model.HoursPerDay-1] != model.LightOff {
		t.Errorf("the dark stretch runs %v..%v",
			cycle[model.LightHours], cycle[model.HoursPerDay-1])
	}
}

func TestCyclePositionsOfAPositiveHour(t *testing.T) {
	cases := []struct {
		hour  int
		want  model.Light
		ofDay int
	}{
		{0, model.LightOn, 0},
		{1, model.LightOn, 1},
		{17, model.LightOn, 17},
		{18, model.LightOff, 18},
		{23, model.LightOff, 23},
		{24, model.LightOn, 0},
		{41, model.LightOn, 17},
		{42, model.LightOff, 18},
		{240, model.LightOn, 0},
		{263, model.LightOff, 23},
	}
	for _, tc := range cases {
		if got := force.LightAt(tc.hour); got != tc.want {
			t.Errorf("LightAt(%d) = %q, want %q", tc.hour, got, tc.want)
		}
		if got := force.HourOfDay(tc.hour); got != tc.ofDay {
			t.Errorf("HourOfDay(%d) = %d, want %d", tc.hour, got, tc.ofDay)
		}
	}
}

func TestCyclePositionsOfANegativeHour(t *testing.T) {
	// The two preparation days run from hour -48 up to hour -1, and the lamps run on
	// the same day there as everywhere else: hour -1 is the last hour of a lighting
	// day, so it is dark, and hour -24 is the first, so it is lit.
	cases := []struct {
		hour  int
		want  model.Light
		ofDay int
	}{
		{-1, model.LightOff, 23},
		{-2, model.LightOff, 22},
		{-3, model.LightOff, 21},
		{-6, model.LightOff, 18},
		{-7, model.LightOn, 17},
		{-24, model.LightOn, 0},
		{-25, model.LightOff, 23},
		{-30, model.LightOff, 18},
		{-31, model.LightOn, 17},
		{-48, model.LightOn, 0},
	}
	for _, tc := range cases {
		if got := force.HourOfDay(tc.hour); got != tc.ofDay {
			t.Errorf("HourOfDay(%d) = %d, want %d: a position on a cycle has to be "+
				"brought back into range", tc.hour, got, tc.ofDay)
		}
		if got := force.LightAt(tc.hour); got != tc.want {
			t.Errorf("LightAt(%d) = %q, want %q", tc.hour, got, tc.want)
		}
	}
}

func TestCyclePositionsOfEveryHourOfThePreparation(t *testing.T) {
	// Every hour of the preparation has to answer, and the answers have to be the
	// same as the hours of a day inside the schedule proper.
	for hour := -force.PrepHours; hour < 0; hour++ {
		ofDay := force.HourOfDay(hour)
		if ofDay < 0 || ofDay >= model.HoursPerDay {
			t.Fatalf("HourOfDay(%d) = %d, which is not an hour of the day", hour, ofDay)
		}
		if got, want := force.LightAt(hour), force.LightAt(hour+force.PrepHours); got != want {
			t.Errorf("LightAt(%d) = %q but LightAt(%d) = %q; the same hour of the "+
				"lighting day has to answer the same way",
				hour, got, hour+force.PrepHours, want)
		}
	}
}

func TestCyclePositionsOfTheShelfRotation(t *testing.T) {
	cases := []struct {
		day  int
		want int
	}{
		{1, 2}, {2, 3}, {3, 1}, {4, 2}, {5, 3},
		{6, 1}, {7, 2}, {8, 3}, {9, 1}, {10, 2}, {11, 3},
	}
	for _, tc := range cases {
		if got := force.ShelfAt(tc.day); got != tc.want {
			t.Errorf("ShelfAt(%d) = %d, want %d", tc.day, got, tc.want)
		}
	}
}

func TestCyclePositionsOfTheShelfOnAPreparationDay(t *testing.T) {
	// The preparation days sit on the rotation too. Day -1 is the day before day 1,
	// so it carries the shelf that comes before day 1's, and day -2 the one before
	// that.
	cases := []struct {
		day  int
		want int
	}{
		{-1, 3},
		{-2, 2},
	}
	for _, tc := range cases {
		got := force.ShelfAt(tc.day)
		if got < 1 || got > model.Shelves {
			t.Errorf("ShelfAt(%d) = %d, which is not a shelf: the room has shelves "+
				"1..%d", tc.day, got, model.Shelves)
		}
		if got != tc.want {
			t.Errorf("ShelfAt(%d) = %d, want %d", tc.day, got, tc.want)
		}
	}
}

func TestCyclePositionsOfEveryShelfInRange(t *testing.T) {
	for day := -force.PrepHours / model.HoursPerDay; day <= model.ForceDays; day++ {
		got := force.ShelfAt(day)
		if got < 1 || got > model.Shelves {
			t.Errorf("ShelfAt(%d) = %d, which is not a shelf", day, got)
		}
	}
}

func TestCyclePositionsCountTheLitHoursOfADay(t *testing.T) {
	cases := []struct {
		from int
		to   int
		want int
	}{
		{0, model.HoursPerDay, model.LightHours},
		{model.HoursPerDay, 2 * model.HoursPerDay, model.LightHours},
		{0, 0, 0},
		{5, 5, 0},
		{0, 6, 6},
		{18, 24, 0},
		{-model.HoursPerDay, 0, model.LightHours},
		{-2 * model.HoursPerDay, -model.HoursPerDay, model.LightHours},
		{-3, 0, 0},
		{-7, -6, 1},
	}
	for _, tc := range cases {
		if got := force.LightHoursIn(tc.from, tc.to); got != tc.want {
			t.Errorf("LightHoursIn(%d, %d) = %d, want %d", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestCyclePositionsOfTheWholeSchedule(t *testing.T) {
	steps := force.Schedule()
	if len(steps) != model.ForceDays+2 {
		t.Fatalf("the schedule has %d day(s), want %d", len(steps), model.ForceDays+2)
	}
	wantDays := []int{-2, -1, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	for i, want := range wantDays {
		if steps[i].Day != want {
			t.Fatalf("day %d of the schedule is %d, want %d", i, steps[i].Day, want)
		}
	}
	for _, step := range steps {
		if step.Shelf < 1 || step.Shelf > model.Shelves {
			t.Errorf("day %d sits on shelf %d, which does not exist", step.Day, step.Shelf)
		}
		if step.LitHours != model.LightHours {
			t.Errorf("day %d has %d lit hour(s), want %d",
				step.Day, step.LitHours, model.LightHours)
		}
	}
	if steps[0].Stage != model.StagePrep || steps[1].Stage != model.StagePrep {
		t.Errorf("the preparation days grade as %q and %q",
			steps[0].Stage, steps[1].Stage)
	}
	if steps[0].TargetTempDeci != 225 || steps[0].TargetHumidity != 78 {
		t.Errorf("day -2 asks for %d and %d%%",
			steps[0].TargetTempDeci, steps[0].TargetHumidity)
	}
}

func TestCyclePositionsOfOneDayOfTheSchedule(t *testing.T) {
	cases := []struct {
		day      int
		stage    model.Stage
		temp     int
		humidity int
		shelf    int
	}{
		{-2, model.StagePrep, 225, 78, 2},
		{-1, model.StagePrep, 225, 78, 3},
		{1, model.StageEarly, 228, 80, 2},
		{5, model.StageEarly, 228, 80, 3},
		{6, model.StageLate, 252, 82, 1},
		{9, model.StageLate, 252, 82, 1},
		{10, model.StageGreen, 258, 84, 2},
		{11, model.StageGreen, 258, 84, 3},
	}
	for _, tc := range cases {
		step, err := force.StepAt(tc.day)
		if err != nil {
			t.Fatalf("StepAt(%d): %v", tc.day, err)
		}
		if step.Stage != tc.stage || step.TargetTempDeci != tc.temp ||
			step.TargetHumidity != tc.humidity || step.Shelf != tc.shelf {
			t.Errorf("StepAt(%d) = %+v, want stage %q / %d / %d%% / shelf %d",
				tc.day, step, tc.stage, tc.temp, tc.humidity, tc.shelf)
		}
	}
}

func TestCyclePositionsRefusals(t *testing.T) {
	for _, day := range []int{0, -3, -10, model.ForceDays + 1, 99} {
		if _, err := force.StepAt(day); err == nil {
			t.Errorf("StepAt(%d) was accepted", day)
		}
	}
}
