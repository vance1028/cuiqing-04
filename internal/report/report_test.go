package report_test

import (
	"context"
	"testing"

	"cuiqing/internal/card"
	"cuiqing/internal/chill"
	"cuiqing/internal/hatch"
	"cuiqing/internal/model"
	"cuiqing/internal/place"
	"cuiqing/internal/probe"
	"cuiqing/internal/report"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
	"cuiqing/internal/sweep"
)

// newReports builds a report service on the demo data set.
func newReports(t *testing.T) (*report.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	chills := chill.New(st)
	places := place.New(st)
	cards := card.New(st, chills)
	hatches := hatch.New(st)
	probes := probe.New(st)
	sweeps := sweep.New(st, probes)
	return report.New(st, chills, places, cards, hatches, probes, sweeps), st
}

func TestOverviewOfTheDemoStation(t *testing.T) {
	reports, _ := newReports(t)

	overview, err := reports.Overview()
	if err != nil {
		t.Fatalf("the overview: %v", err)
	}
	want := map[string][2]int{
		"lots":               {overview.Lots, 10},
		"sheets":             {overview.Sheets, 208},
		"eggs":               {overview.Eggs, 5200000},
		"chilling":           {overview.Chilling, 2},
		"forcing":            {overview.Forcing, 3},
		"greened":            {overview.Greened, 1},
		"hatched":            {overview.Hatched, 2},
		"scrapped":           {overview.Scrapped, 1},
		"bathed":             {overview.Bathed, 4},
		"chill_ready":        {overview.ChillReady, 6},
		"rooms":              {overview.Rooms, 6},
		"cold_rooms":         {overview.ColdRooms, 2},
		"force_rooms":        {overview.ForceRooms, 4},
		"trays":              {overview.Trays, 136},
		"trays_used":         {overview.TraysUsed, 12},
		"sensors_out":        {overview.SensorsOut, 1},
		"off_band":           {overview.OffBand, 2},
		"mean_hatch_percent": {overview.MeanHatchPercent, 93},
		"varieties":          {overview.Varieties, 3},
		"chilled_percent":    {overview.ChilledPercent(), 20},
		"tray_percent":       {overview.TrayPercent(), 8},
	}
	for name, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("%s = %d, want %d", name, pair[0], pair[1])
		}
	}
}

func TestOverviewOfAnEmptyStation(t *testing.T) {
	st := store.New()
	chills := chill.New(st)
	places := place.New(st)
	probes := probe.New(st)
	reports := report.New(st, chills, places, card.New(st, chills),
		hatch.New(st), probes, sweep.New(st, probes))

	overview, err := reports.Overview()
	if err != nil {
		t.Fatalf("the overview of nothing: %v", err)
	}
	if overview.Lots != 0 || overview.Rooms != 0 {
		t.Errorf("the overview of nothing = %+v", overview)
	}
	if overview.ChilledPercent() != 0 || overview.TrayPercent() != 0 {
		t.Errorf("the shares of nothing are %d%% and %d%%",
			overview.ChilledPercent(), overview.TrayPercent())
	}
}

func TestLotsReport(t *testing.T) {
	reports, _ := newReports(t)

	rows, err := reports.Lots()
	if err != nil {
		t.Fatalf("the lot report: %v", err)
	}
	if len(rows) != 10 {
		t.Fatalf("%d row(s), want 10", len(rows))
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].LotID >= rows[i].LotID {
			t.Errorf("row %d (%s) is not before row %d (%s)",
				i-1, rows[i-1].LotID, i, rows[i].LotID)
		}
	}
	first := rows[0]
	if first.LotID != "CQ-0001" || first.Sheets != 40 || first.ChilledDays != 45 {
		t.Errorf("the first row = %+v", first)
	}
	if !first.ChillReady || first.Bathed || first.BathLabel != "未浸酸" {
		t.Errorf("the first row = %+v", first)
	}
	bathed := 0
	for _, row := range rows {
		if row.Bathed {
			bathed++
			if row.BathLabel == "未浸酸" {
				t.Errorf("%s was bathed but its label says otherwise", row.LotID)
			}
		}
	}
	if bathed != 4 {
		t.Errorf("%d bathed row(s), want 4", bathed)
	}
}

func TestCardsReport(t *testing.T) {
	reports, _ := newReports(t)

	cards, err := reports.Cards()
	if err != nil {
		t.Fatalf("the cards: %v", err)
	}
	if len(cards) != 10 {
		t.Fatalf("%d card(s), want 10", len(cards))
	}
	one, err := reports.Card("CQ-0004")
	if err != nil {
		t.Fatalf("the card of CQ-0004: %v", err)
	}
	if one.ForceDay != 7 || one.Stage != model.StageLate || one.Shelf != 2 {
		t.Errorf("the card = day %d / %q / shelf %d", one.ForceDay, one.Stage, one.Shelf)
	}
	tally, err := reports.BathTallies()
	if err != nil {
		t.Fatalf("the bath tally: %v", err)
	}
	if tally.Bathed != 4 || tally.Plain != 6 {
		t.Errorf("the bath tally = %+v", tally)
	}
}

func TestChillReport(t *testing.T) {
	reports, _ := newReports(t)

	verdicts := reports.ChillVerdicts()
	if len(verdicts) != 10 {
		t.Fatalf("%d verdict(s), want 10", len(verdicts))
	}
	totals := reports.ChillTallies()
	if totals.Ready != 6 || totals.Short != 2 || totals.Long != 1 || totals.Warm != 1 {
		t.Errorf("the tally = %+v", totals)
	}
}

func TestScheduleReport(t *testing.T) {
	reports, _ := newReports(t)

	steps := reports.Schedule()
	if len(steps) != model.ForceDays+2 {
		t.Fatalf("%d day(s), want %d", len(steps), model.ForceDays+2)
	}
	if steps[0].Day != -2 || steps[len(steps)-1].Day != model.ForceDays {
		t.Errorf("the schedule runs day %d..%d", steps[0].Day, steps[len(steps)-1].Day)
	}
}

func TestRoomsReport(t *testing.T) {
	reports, _ := newReports(t)

	rows, err := reports.Rooms()
	if err != nil {
		t.Fatalf("the room report: %v", err)
	}
	if len(rows) != 6 {
		t.Fatalf("%d row(s), want 6", len(rows))
	}
	trays, covered, sheets := 0, 0, 0
	for _, row := range rows {
		trays += row.Trays
		covered += row.Covered
		sheets += row.Sheets
	}
	if trays != 12 {
		t.Errorf("the layouts use %d tray(s), want 12", trays)
	}
	if covered != sheets {
		t.Errorf("the trays cover %d of %d sheet(s)", covered, sheets)
	}
	if sheets != 151 {
		t.Errorf("the rooms hold %d sheet(s), want 151", sheets)
	}

	layout, err := reports.Layout(seed.ForceRoomID)
	if err != nil {
		t.Fatalf("the layout of %s: %v", seed.ForceRoomID, err)
	}
	if len(layout.Trays) != 3 || layout.Covered != 30 {
		t.Errorf("the layout = %d tray(s) covering %d", len(layout.Trays), layout.Covered)
	}
}

func TestHatchReport(t *testing.T) {
	reports, _ := newReports(t)

	rows := reports.HatchRows()
	if len(rows) != 2 {
		t.Fatalf("%d hatched row(s), want 2", len(rows))
	}
	bands := reports.HatchBands()
	if len(bands) != 3 {
		t.Fatalf("%d band(s), want 3", len(bands))
	}
	varieties := reports.HatchVarieties()
	if len(varieties) != 2 {
		t.Fatalf("%d hatched variety(ies), want 2", len(varieties))
	}
	totals := reports.HatchTotals()
	if totals.Lots != 2 || totals.MeanHatchPercent != 93 {
		t.Errorf("the totals = %+v", totals)
	}
	worst := reports.Worst()
	if len(worst) != 1 || worst[0].LotID != "CQ-0007" {
		t.Errorf("the worst rows = %+v", worst)
	}
}

func TestVarietiesReport(t *testing.T) {
	reports, _ := newReports(t)

	rows := reports.Varieties()
	if len(rows) != 3 {
		t.Fatalf("%d variety(ies), want 3: %+v", len(rows), rows)
	}
	byName := map[string]int{}
	sheets := 0
	for _, row := range rows {
		byName[row.Variety] = row.Lots
		sheets += row.Sheets
	}
	if byName[seed.VarietyChunlei] != 3 || byName[seed.VarietyJingsu] != 3 ||
		byName[seed.VarietyQiufeng] != 4 {
		t.Errorf("the varieties hold %v lot(s)", byName)
	}
	if sheets != 208 {
		t.Errorf("the varieties hold %d sheet(s), want 208", sheets)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Variety >= rows[i].Variety {
			t.Errorf("the varieties are not sorted")
		}
	}
}

func TestStatesReport(t *testing.T) {
	reports, _ := newReports(t)

	rows := reports.States()
	if len(rows) != 6 {
		t.Fatalf("%d state(s), want 6", len(rows))
	}
	want := []struct {
		state  model.LotState
		lots   int
		sheets int
	}{
		{model.LotStored, 1, 22},
		{model.LotChilled, 2, 70},
		{model.LotForcing, 3, 46},
		{model.LotGreened, 1, 25},
		{model.LotHatched, 2, 35},
		{model.LotScrapped, 1, 10},
	}
	for i, one := range want {
		got := rows[i]
		if got.State != one.state {
			t.Fatalf("row %d is %s, want %s", i, got.State, one.state)
		}
		if got.Lots != one.lots || got.Sheets != one.sheets {
			t.Errorf("%s holds %d lot(s) and %d sheet(s), want %d and %d",
				got.State, got.Lots, got.Sheets, one.lots, one.sheets)
		}
		if got.Label == "" {
			t.Errorf("%s has no label", got.State)
		}
	}
}

func TestClimateAndReadings(t *testing.T) {
	reports, _ := newReports(t)

	rows, err := reports.Climate(context.Background())
	if err != nil {
		t.Fatalf("the climate: %v", err)
	}
	if len(rows) != 6 {
		t.Fatalf("%d row(s), want 6", len(rows))
	}
	failed := 0
	for _, row := range rows {
		if row.Code != "" {
			failed++
		}
	}
	if failed != 3 {
		t.Errorf("%d room(s) failed, want 3", failed)
	}
	// Three rooms read cleanly, so three readings were booked.
	if got := len(reports.Readings("")); got != 3 {
		t.Errorf("%d reading(s) were booked, want 3", got)
	}
	if got := len(reports.Readings(seed.ForceRoomID)); got != 1 {
		t.Errorf("%d reading(s) of %s", got, seed.ForceRoomID)
	}
}

func TestSweepThroughTheReport(t *testing.T) {
	reports, _ := newReports(t)

	round, err := reports.Round(context.Background())
	if err != nil {
		t.Fatalf("a round: %v", err)
	}
	if round.Looked != 5 || round.Skipped != 1 {
		t.Errorf("the round = %d looked / %d skipped", round.Looked, round.Skipped)
	}
	totals := reports.SweepTotals()
	if totals.Rounds != 1 || totals.Walked != 5 || totals.Skipped != 1 {
		t.Errorf("the sweep totals = %+v", totals)
	}
}

func TestOverviewFollowsAChange(t *testing.T) {
	reports, st := newReports(t)

	if err := st.SetLotState("CQ-0010", model.LotChilled); err != nil {
		t.Fatalf("chill CQ-0010: %v", err)
	}
	if err := st.SetChill("CQ-0010", model.Chill{Days: 40, TempDeci: 35}); err != nil {
		t.Fatalf("set the cold storage of CQ-0010: %v", err)
	}
	overview, err := reports.Overview()
	if err != nil {
		t.Fatalf("the overview: %v", err)
	}
	if overview.Chilling != 3 {
		t.Errorf("%d lot(s) are chilling, want 3", overview.Chilling)
	}
	if overview.ChillReady != 7 {
		t.Errorf("%d lot(s) may be forced, want 7", overview.ChillReady)
	}
}
