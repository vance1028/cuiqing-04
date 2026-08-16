package model_test

import (
	"testing"

	"cuiqing/internal/model"
)

func TestLotStatesAreKnown(t *testing.T) {
	states := model.LotStates()
	if len(states) != 6 {
		t.Fatalf("%d state(s), want 6", len(states))
	}
	for _, state := range states {
		if !model.KnownLotState(state) {
			t.Errorf("the state %q is listed but not known", state)
		}
		if model.LotStateLabel(state) == string(state) {
			t.Errorf("the state %q has no label of its own", state)
		}
	}
	for _, state := range []model.LotState{"", "frozen", "Stored"} {
		if model.KnownLotState(state) {
			t.Errorf("the state %q counts as known", state)
		}
	}
	if got := model.LotStateLabel("frozen"); got != "frozen" {
		t.Errorf("an unknown state renders as %q", got)
	}
}

func TestRoomKindsAreKnown(t *testing.T) {
	kinds := model.RoomKinds()
	if len(kinds) != 2 {
		t.Fatalf("%d kind(s), want 2", len(kinds))
	}
	if model.RoomKindLabel(model.RoomCold) != "冷库" {
		t.Errorf("a cold store is labelled %q", model.RoomKindLabel(model.RoomCold))
	}
	if model.RoomKindLabel(model.RoomForce) != "催青室" {
		t.Errorf("a forcing room is labelled %q", model.RoomKindLabel(model.RoomForce))
	}
	if model.KnownRoomKind("shed") {
		t.Errorf("an unknown kind counts as known")
	}
}

func TestSensorStatesAreKnown(t *testing.T) {
	if len(model.SensorStates()) != 3 {
		t.Fatalf("%d sensor state(s), want 3", len(model.SensorStates()))
	}
	for _, state := range model.SensorStates() {
		if !model.KnownSensorState(state) {
			t.Errorf("the sensor state %q is listed but not known", state)
		}
	}
	if model.KnownSensorState("flat") {
		t.Errorf("an unknown sensor state counts as known")
	}
}

func TestStagesHaveLabels(t *testing.T) {
	stages := model.Stages()
	if len(stages) != 4 {
		t.Fatalf("%d stage(s), want 4", len(stages))
	}
	want := map[model.Stage]string{
		model.StagePrep:  "预备",
		model.StageEarly: "前期",
		model.StageLate:  "后期",
		model.StageGreen: "转青",
	}
	for _, stage := range stages {
		if got := model.StageLabel(stage); got != want[stage] {
			t.Errorf("the stage %q is labelled %q, want %q", stage, got, want[stage])
		}
	}
	if got := model.StageLabel("cold"); got != "cold" {
		t.Errorf("an unknown stage renders as %q", got)
	}
}

func TestLightLabels(t *testing.T) {
	if got := model.LightLabel(model.LightOn); got != "明" {
		t.Errorf("the lit half is labelled %q", got)
	}
	if got := model.LightLabel(model.LightOff); got != "暗" {
		t.Errorf("the dark half is labelled %q", got)
	}
	if got := model.LightLabel("dim"); got != "dim" {
		t.Errorf("an unknown half renders as %q", got)
	}
}

func TestDeciLabel(t *testing.T) {
	cases := []struct {
		deci int
		want string
	}{
		{0, "0.0℃"},
		{5, "0.5℃"},
		{32, "3.2℃"},
		{228, "22.8℃"},
		{255, "25.5℃"},
		{478, "47.8℃"},
		{-15, "-1.5℃"},
		{-100, "-10.0℃"},
	}
	for _, tc := range cases {
		if got := model.DeciLabel(tc.deci); got != tc.want {
			t.Errorf("DeciLabel(%d) = %q, want %q", tc.deci, got, tc.want)
		}
	}
}

func TestLotEggsAndSheets(t *testing.T) {
	lot := model.Lot{ID: "CQ-0001", Sheets: 40}
	if got := lot.Eggs(); got != 40*model.EggsPerSheet {
		t.Errorf("a 40 sheet lot holds %d egg(s)", got)
	}
	if lot.Acided() {
		t.Errorf("a lot without a bath record says it was bathed")
	}
	lot.Acid = &model.Acid{Minutes: 5, Gravity: 1075, TempDeci: 460}
	if !lot.Acided() {
		t.Errorf("a lot with a bath record says it was not bathed")
	}
}

func TestLotChillChecks(t *testing.T) {
	cases := []struct {
		name  string
		chill model.Chill
		short bool
		long  bool
		warm  bool
		ok    bool
	}{
		{"just right", model.Chill{Days: 45, TempDeci: 32}, false, false, false, true},
		{"at the floor", model.Chill{Days: model.ChillMinDays, TempDeci: 32}, false, false, false, true},
		{"one short", model.Chill{Days: model.ChillMinDays - 1, TempDeci: 32}, true, false, false, false},
		{"at the ceiling", model.Chill{Days: model.ChillMaxDays, TempDeci: 32}, false, false, false, true},
		{"one long", model.Chill{Days: model.ChillMaxDays + 1, TempDeci: 32}, false, true, false, false},
		{"too warm", model.Chill{Days: 45, TempDeci: 72}, false, false, true, false},
		{"too cold", model.Chill{Days: 45, TempDeci: 10}, false, false, true, false},
		{"never chilled", model.Chill{}, true, false, false, false},
	}
	for _, tc := range cases {
		lot := model.Lot{ID: "CQ-0001", Sheets: 10, Chill: tc.chill}
		if got := lot.ChillShort(); got != tc.short {
			t.Errorf("%s: ChillShort = %v", tc.name, got)
		}
		if got := lot.ChillLong(); got != tc.long {
			t.Errorf("%s: ChillLong = %v", tc.name, got)
		}
		if got := lot.ChillWarm(); got != tc.warm {
			t.Errorf("%s: ChillWarm = %v", tc.name, got)
		}
		if got := lot.ChillOK(); got != tc.ok {
			t.Errorf("%s: ChillOK = %v", tc.name, got)
		}
	}
}

func TestLotForcingProgress(t *testing.T) {
	cases := []struct {
		day      int
		left     int
		progress int
	}{
		{0, model.ForceDays, 0},
		{1, 10, 9},
		{4, 7, 36},
		{7, 4, 63},
		{9, 2, 81},
		{10, 1, 90},
		{model.ForceDays, 0, 100},
	}
	for _, tc := range cases {
		lot := model.Lot{ID: "CQ-0001", Sheets: 10, ForceDay: tc.day}
		if got := lot.DaysLeft(); got != tc.left {
			t.Errorf("day %d: DaysLeft = %d, want %d", tc.day, got, tc.left)
		}
		if got := lot.Progress(); got != tc.progress {
			t.Errorf("day %d: Progress = %d, want %d", tc.day, got, tc.progress)
		}
	}
}

func TestLotStateHelpers(t *testing.T) {
	cases := []struct {
		state   model.LotState
		roomID  string
		alive   bool
		shelf   bool
		forcing bool
		done    bool
	}{
		{model.LotStored, "", true, false, false, false},
		{model.LotChilled, "CQ-C1", true, true, false, false},
		{model.LotChilled, "", true, false, false, false},
		{model.LotForcing, "CQ-F1", true, true, true, false},
		{model.LotGreened, "CQ-F2", true, false, false, false},
		{model.LotHatched, "", true, false, false, true},
		{model.LotScrapped, "CQ-C2", false, false, false, true},
	}
	for _, tc := range cases {
		lot := model.Lot{ID: "CQ-0001", Sheets: 10, State: tc.state, RoomID: tc.roomID}
		if got := lot.Alive(); got != tc.alive {
			t.Errorf("%s: Alive = %v", tc.state, got)
		}
		if got := lot.OnTheShelf(); got != tc.shelf {
			t.Errorf("%s in %q: OnTheShelf = %v", tc.state, tc.roomID, got)
		}
		if got := lot.Forcing(); got != tc.forcing {
			t.Errorf("%s: Forcing = %v", tc.state, got)
		}
		if got := lot.Done(); got != tc.done {
			t.Errorf("%s: Done = %v", tc.state, got)
		}
	}
}

func TestLotHatchBand(t *testing.T) {
	cases := []struct {
		percent int
		want    string
	}{
		{0, "none"},
		{1, "poor"},
		{89, "poor"},
		{90, "fair"},
		{94, "fair"},
		{95, "good"},
		{100, "good"},
	}
	for _, tc := range cases {
		lot := model.Lot{ID: "CQ-0001", Sheets: 10, HatchPercent: tc.percent}
		if got := lot.HatchBand(); got != tc.want {
			t.Errorf("%d%% grades as %q, want %q", tc.percent, got, tc.want)
		}
	}
}

func TestLotCloneSharesNothing(t *testing.T) {
	lot := model.Lot{
		ID: "CQ-0001", Sheets: 10,
		Acid: &model.Acid{Minutes: 5, Gravity: 1075, TempDeci: 460},
	}
	copied := lot.Clone()
	if copied.Acid == lot.Acid {
		t.Fatalf("the clone shares its bath record with the original")
	}
	copied.Acid.Minutes = 99
	if lot.Acid.Minutes != 5 {
		t.Errorf("changing the clone changed the original: %d", lot.Acid.Minutes)
	}

	plain := model.Lot{ID: "CQ-0002", Sheets: 10}
	if plain.Clone().Acid != nil {
		t.Errorf("the clone of an unbathed lot carries a bath record")
	}
}

func TestRoomHelpers(t *testing.T) {
	cold := model.Room{
		ID: "CQ-C1", Kind: model.RoomCold, Trays: 40, SheetsPerTray: 20,
		TempDeci: 32, HumidityPercent: 60, Sensor: model.SensorBusy,
	}
	if got := cold.Sheets(); got != 800 {
		t.Errorf("the cold store holds %d sheet(s)", got)
	}
	if got := cold.TempLabel(); got != "3.2℃" {
		t.Errorf("the cold store reads %q", got)
	}
	if !cold.TempOK() || !cold.HumidityOK() || !cold.Answers() {
		t.Errorf("the cold store = %+v", cold)
	}

	cold.TempDeci = 68
	if cold.TempOK() {
		t.Errorf("a cold store at 6.8℃ is inside its band")
	}

	force := model.Room{
		ID: "CQ-F1", Kind: model.RoomForce, Trays: 24, SheetsPerTray: 15,
		TempDeci: 228, HumidityPercent: 80, Sensor: model.SensorOK,
	}
	if !force.TempOK() || !force.HumidityOK() {
		t.Errorf("the forcing room = %+v", force)
	}
	force.HumidityPercent = 88
	if force.HumidityOK() {
		t.Errorf("a forcing room at 88%% humidity is inside its band")
	}
	force.TempDeci = 300
	if force.TempOK() {
		t.Errorf("a forcing room at 30.0℃ is inside its band")
	}
	force.Sensor = model.SensorGone
	if force.Answers() {
		t.Errorf("a room whose sensor is gone says it answers")
	}

	odd := model.Room{ID: "CQ-X1", Kind: "shed", TempDeci: 228}
	if odd.TempOK() {
		t.Errorf("a room of an unknown kind is inside a band")
	}
	if !odd.HumidityOK() {
		t.Errorf("a room of an unknown kind is held to a humidity band")
	}
}

func TestReadingTempLabel(t *testing.T) {
	reading := model.Reading{RoomID: "CQ-F1", TempDeci: 252, HumidityPercent: 82}
	if got := reading.TempLabel(); got != "25.2℃" {
		t.Errorf("the reading renders as %q", got)
	}
}

func TestConstantsHangTogether(t *testing.T) {
	if model.ChillMinDays >= model.ChillMaxDays {
		t.Errorf("the cold storage band is the wrong way round")
	}
	if model.ChillTempFloorDeci >= model.ChillTempCeilingDeci {
		t.Errorf("the cold storage temperature band is the wrong way round")
	}
	if model.ForceTempFloorDeci >= model.ForceTempCeilingDeci {
		t.Errorf("the forcing temperature band is the wrong way round")
	}
	if model.HumidityFloor >= model.HumidityCeiling {
		t.Errorf("the humidity band is the wrong way round")
	}
	if model.LightHours >= model.HoursPerDay {
		t.Errorf("the lamps are on for the whole day")
	}
	if model.HatchFair >= model.HatchGood {
		t.Errorf("the hatch grades are the wrong way round")
	}
	if model.Shelves <= 0 || model.ForceDays <= 0 || model.EggsPerSheet <= 0 {
		t.Errorf("a count is not positive")
	}
}
