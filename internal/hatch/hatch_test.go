package hatch_test

import (
	"errors"
	"testing"

	"cuiqing/internal/errs"
	"cuiqing/internal/hatch"
	"cuiqing/internal/model"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
)

// newHatches builds a hatch service on the demo data set.
func newHatches(t *testing.T) (*hatch.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return hatch.New(st), st
}

func TestAllListsOnlyTheHatchedLots(t *testing.T) {
	hatches, _ := newHatches(t)

	rows := hatches.All()
	if len(rows) != 2 {
		t.Fatalf("%d hatched lot(s), want 2", len(rows))
	}
	if rows[0].LotID != "CQ-0006" || rows[0].HatchPercent != 96 {
		t.Errorf("the best lot = %s / %d%%", rows[0].LotID, rows[0].HatchPercent)
	}
	if rows[1].LotID != "CQ-0007" || rows[1].HatchPercent != 91 {
		t.Errorf("the second lot = %s / %d%%", rows[1].LotID, rows[1].HatchPercent)
	}
	if rows[0].Band != "good" || rows[1].Band != "fair" {
		t.Errorf("the grades are %q and %q", rows[0].Band, rows[1].Band)
	}
}

func TestRowArithmetic(t *testing.T) {
	hatches, _ := newHatches(t)

	row, err := hatches.Of(seed.HatchedLotID)
	if err != nil {
		t.Fatalf("the row of %s: %v", seed.HatchedLotID, err)
	}
	if row.Sheets != 15 || row.Eggs != 375000 {
		t.Errorf("the row = %d sheet(s) / %d egg(s)", row.Sheets, row.Eggs)
	}
	if row.Hatched != 360000 {
		t.Errorf("%d egg(s) hatched, want 360000", row.Hatched)
	}
	if row.GreenPercent != 97 || !row.Bathed {
		t.Errorf("the row = %d%% green / bathed %v", row.GreenPercent, row.Bathed)
	}
	if row.Variety != seed.VarietyQiufeng {
		t.Errorf("the row is of %q", row.Variety)
	}
}

func TestOfALotThatHasNotHatched(t *testing.T) {
	hatches, _ := newHatches(t)

	if _, err := hatches.Of(seed.PlainLotID); !errors.Is(err, errs.LotIdle) {
		t.Errorf("a lot that has not hatched gave %v", err)
	}
	if _, err := hatches.Of("CQ-9999"); !errors.Is(err, errs.LotNotFound) {
		t.Errorf("a lot that does not exist gave %v", err)
	}
}

func TestBands(t *testing.T) {
	hatches, _ := newHatches(t)

	bands := hatches.Bands()
	if len(bands) != 3 {
		t.Fatalf("%d band(s), want 3", len(bands))
	}
	want := []struct {
		name   string
		label  string
		lots   int
		sheets int
	}{
		{"good", "优", 1, 15},
		{"fair", "良", 1, 20},
		{"poor", "差", 0, 0},
	}
	for i, one := range want {
		got := bands[i]
		if got.Name != one.name || got.Label != one.label {
			t.Errorf("band %d = %q / %q, want %q / %q",
				i, got.Name, got.Label, one.name, one.label)
		}
		if got.Lots != one.lots || got.Sheets != one.sheets {
			t.Errorf("band %q holds %d lot(s) and %d sheet(s), want %d and %d",
				got.Name, got.Lots, got.Sheets, one.lots, one.sheets)
		}
	}
}

func TestVarietiesOfTheHatchedLots(t *testing.T) {
	hatches, _ := newHatches(t)

	rows := hatches.Varieties()
	if len(rows) != 2 {
		t.Fatalf("%d variety(ies), want 2: %+v", len(rows), rows)
	}
	byName := map[string]int{}
	best := map[string]string{}
	for _, row := range rows {
		byName[row.Variety] = row.MeanHatchPercent
		best[row.Variety] = row.BestLotID
	}
	if byName[seed.VarietyChunlei] != 91 {
		t.Errorf("%s hatched at %d%%", seed.VarietyChunlei, byName[seed.VarietyChunlei])
	}
	if byName[seed.VarietyQiufeng] != 96 {
		t.Errorf("%s hatched at %d%%", seed.VarietyQiufeng, byName[seed.VarietyQiufeng])
	}
	if best[seed.VarietyQiufeng] != "CQ-0006" {
		t.Errorf("the best %s lot is %s", seed.VarietyQiufeng, best[seed.VarietyQiufeng])
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Variety >= rows[i].Variety {
			t.Errorf("the varieties are not sorted: %q then %q",
				rows[i-1].Variety, rows[i].Variety)
		}
	}
}

func TestSum(t *testing.T) {
	hatches, _ := newHatches(t)

	totals := hatches.Sum()
	if totals.Lots != 2 || totals.Sheets != 35 {
		t.Fatalf("the totals = %+v, want 2 lots / 35 sheets", totals)
	}
	if totals.Eggs != 875000 || totals.Hatched != 815000 {
		t.Errorf("the totals = %d egg(s) / %d hatched", totals.Eggs, totals.Hatched)
	}
	if totals.MeanHatchPercent != 93 {
		t.Errorf("the mean is %d%%, want 93", totals.MeanHatchPercent)
	}
	if totals.BestLotID != "CQ-0006" || totals.WorstLotID != "CQ-0007" {
		t.Errorf("best %s, worst %s", totals.BestLotID, totals.WorstLotID)
	}
	if totals.Good != 1 || totals.Poor != 0 {
		t.Errorf("the totals = %d good / %d poor", totals.Good, totals.Poor)
	}
}

func TestSumOfNothing(t *testing.T) {
	st := store.New()
	hatches := hatch.New(st)

	totals := hatches.Sum()
	if totals.Lots != 0 || totals.MeanHatchPercent != 0 {
		t.Errorf("the totals of nothing = %+v", totals)
	}
	if totals.BestLotID != "" || totals.WorstLotID != "" {
		t.Errorf("the totals of nothing name %q and %q",
			totals.BestLotID, totals.WorstLotID)
	}
	if got := len(hatches.All()); got != 0 {
		t.Errorf("%d row(s) with nothing on the books", got)
	}
	if got := len(hatches.Worst()); got != 0 {
		t.Errorf("%d worst row(s) with nothing on the books", got)
	}
}

func TestWorst(t *testing.T) {
	hatches, _ := newHatches(t)

	rows := hatches.Worst()
	if len(rows) != 1 {
		t.Fatalf("%d lot(s) below good, want 1", len(rows))
	}
	if rows[0].LotID != "CQ-0007" {
		t.Errorf("the worst lot is %s", rows[0].LotID)
	}
}

func TestWorstIsWorstFirst(t *testing.T) {
	hatches, st := newHatches(t)

	// Give three more lots a poor hatch rate and they come back worst first.
	for _, one := range []struct {
		lotID   string
		percent int
	}{
		{"CQ-0001", 80},
		{"CQ-0002", 70},
		{"CQ-0003", 90},
	} {
		if err := st.SetHatch(one.lotID, one.percent); err != nil {
			t.Fatalf("set the hatch share of %s: %v", one.lotID, err)
		}
	}
	rows := hatches.Worst()
	want := []string{"CQ-0002", "CQ-0001", "CQ-0003", "CQ-0007"}
	if len(rows) != len(want) {
		t.Fatalf("%d lot(s) below good, want %d", len(rows), len(want))
	}
	for i, one := range want {
		if rows[i].LotID != one {
			t.Errorf("row %d is %s, want %s", i, rows[i].LotID, one)
		}
	}
}

func TestTiesAreBrokenByIdentifier(t *testing.T) {
	hatches, st := newHatches(t)

	for _, id := range []string{"CQ-0003", "CQ-0001", "CQ-0002"} {
		if err := st.SetHatch(id, 96); err != nil {
			t.Fatalf("set the hatch share of %s: %v", id, err)
		}
	}
	rows := hatches.All()
	want := []string{"CQ-0001", "CQ-0002", "CQ-0003", "CQ-0006", "CQ-0007"}
	if len(rows) != len(want) {
		t.Fatalf("%d row(s), want %d", len(rows), len(want))
	}
	for i, one := range want {
		if rows[i].LotID != one {
			t.Errorf("row %d is %s, want %s", i, rows[i].LotID, one)
		}
	}
}

func TestBandsAfterEveryGradeIsRepresented(t *testing.T) {
	hatches, st := newHatches(t)

	if err := st.SetHatch("CQ-0001", 60); err != nil {
		t.Fatalf("set a poor hatch share: %v", err)
	}
	bands := hatches.Bands()
	byName := map[string]hatch.Band{}
	for _, band := range bands {
		byName[band.Name] = band
	}
	if byName["poor"].Lots != 1 || byName["poor"].Sheets != 40 {
		t.Errorf("the poor band = %+v", byName["poor"])
	}
	if byName["good"].Lots != 1 || byName["fair"].Lots != 1 {
		t.Errorf("the good and fair bands = %+v / %+v", byName["good"], byName["fair"])
	}
}

func TestHatchedCountFollowsTheShare(t *testing.T) {
	hatches, st := newHatches(t)

	cases := []struct {
		percent int
		want    int
	}{
		{100, 375000},
		{50, 187500},
		{1, 3750},
	}
	for _, tc := range cases {
		if err := st.SetHatch(seed.HatchedLotID, tc.percent); err != nil {
			t.Fatalf("set %d%%: %v", tc.percent, err)
		}
		row, err := hatches.Of(seed.HatchedLotID)
		if err != nil {
			t.Fatalf("the row: %v", err)
		}
		if row.Hatched != tc.want {
			t.Errorf("at %d%% the lot hatched %d, want %d",
				tc.percent, row.Hatched, tc.want)
		}
	}
}

func TestBandBoundaries(t *testing.T) {
	hatches, st := newHatches(t)

	cases := []struct {
		percent int
		want    string
	}{
		{model.HatchGood, "good"},
		{model.HatchGood - 1, "fair"},
		{model.HatchFair, "fair"},
		{model.HatchFair - 1, "poor"},
	}
	for _, tc := range cases {
		if err := st.SetHatch(seed.HatchedLotID, tc.percent); err != nil {
			t.Fatalf("set %d%%: %v", tc.percent, err)
		}
		row, err := hatches.Of(seed.HatchedLotID)
		if err != nil {
			t.Fatalf("the row: %v", err)
		}
		if row.Band != tc.want {
			t.Errorf("%d%% grades as %q, want %q", tc.percent, row.Band, tc.want)
		}
	}
}
