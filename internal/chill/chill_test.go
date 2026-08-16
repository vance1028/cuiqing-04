package chill_test

import (
	"errors"
	"strings"
	"testing"

	"cuiqing/internal/chill"
	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
)

// newChills builds a chill service on the demo data set.
func newChills(t *testing.T) (*chill.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return chill.New(st), st
}

func TestVerdictOfEveryDemoLot(t *testing.T) {
	chills, _ := newChills(t)

	cases := []struct {
		lotID string
		days  int
		ready bool
		short bool
		long  bool
		warm  bool
	}{
		{"CQ-0001", 45, true, false, false, false},
		{"CQ-0002", 20, false, true, false, false},
		{"CQ-0003", 60, true, false, false, false},
		{"CQ-0004", 50, true, false, false, false},
		{"CQ-0005", 75, true, false, false, false},
		{"CQ-0006", 55, true, false, false, false},
		{"CQ-0007", 130, false, false, true, false},
		{"CQ-0008", 40, false, false, false, true},
		{"CQ-0009", 48, true, false, false, false},
		{"CQ-0010", 0, false, true, false, false},
	}
	for _, tc := range cases {
		verdict, err := chills.Of(tc.lotID)
		if err != nil {
			t.Fatalf("the verdict of %s: %v", tc.lotID, err)
		}
		if verdict.Days != tc.days {
			t.Errorf("%s spent %d day(s) cold, want %d", tc.lotID, verdict.Days, tc.days)
		}
		if verdict.Ready != tc.ready || verdict.Short != tc.short ||
			verdict.Long != tc.long || verdict.Warm != tc.warm {
			t.Errorf("%s = %+v, want ready %v / short %v / long %v / warm %v",
				tc.lotID, verdict, tc.ready, tc.short, tc.long, tc.warm)
		}
		if verdict.Note == "" {
			t.Errorf("%s has no note", tc.lotID)
		}
	}
}

func TestVerdictNotes(t *testing.T) {
	chills, _ := newChills(t)

	cases := []struct {
		lotID string
		want  string
	}{
		{"CQ-0001", "冷藏合格 45 天"},
		{"CQ-0002", "冷藏不足，还差 10 天"},
		{"CQ-0007", "冷藏超期 10 天"},
		{"CQ-0008", "冷藏温度越限 7.2℃"},
		{"CQ-0010", "冷藏不足，还差 30 天"},
	}
	for _, tc := range cases {
		verdict, err := chills.Of(tc.lotID)
		if err != nil {
			t.Fatalf("the verdict of %s: %v", tc.lotID, err)
		}
		if verdict.Note != tc.want {
			t.Errorf("%s reads %q, want %q", tc.lotID, verdict.Note, tc.want)
		}
	}
}

func TestVerdictDaysShort(t *testing.T) {
	chills, st := newChills(t)

	cases := []struct {
		days int
		want int
	}{
		{0, model.ChillMinDays},
		{10, 20},
		{29, 1},
		{30, 0},
		{60, 0},
	}
	for _, tc := range cases {
		if err := st.SetChill("CQ-0001", model.Chill{Days: tc.days, TempDeci: 32}); err != nil {
			t.Fatalf("set %d day(s): %v", tc.days, err)
		}
		verdict, err := chills.Of("CQ-0001")
		if err != nil {
			t.Fatalf("the verdict: %v", err)
		}
		if verdict.DaysShort != tc.want {
			t.Errorf("with %d day(s) the verdict says %d short, want %d",
				tc.days, verdict.DaysShort, tc.want)
		}
	}
}

func TestVerdictTemperatureLabel(t *testing.T) {
	chills, _ := newChills(t)

	verdict, err := chills.Of("CQ-0008")
	if err != nil {
		t.Fatalf("the verdict: %v", err)
	}
	if verdict.TempDeci != 72 || verdict.TempLabel != "7.2℃" {
		t.Errorf("the verdict reads %d / %q", verdict.TempDeci, verdict.TempLabel)
	}
}

func TestAllIsSortedByIdentifier(t *testing.T) {
	chills, _ := newChills(t)

	all := chills.All()
	if len(all) != 10 {
		t.Fatalf("%d verdict(s), want 10", len(all))
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].LotID >= all[i].LotID {
			t.Errorf("verdict %d (%s) is not before %d (%s)",
				i-1, all[i-1].LotID, i, all[i].LotID)
		}
	}
}

func TestTallies(t *testing.T) {
	chills, _ := newChills(t)

	tally := chills.Tallies()
	if tally.Lots != 10 || tally.Ready != 6 {
		t.Fatalf("the tally = %+v, want 10 lots / 6 ready", tally)
	}
	if tally.Short != 2 || tally.Long != 1 || tally.Warm != 1 {
		t.Errorf("the tally = %d short / %d long / %d warm",
			tally.Short, tally.Long, tally.Warm)
	}
	if tally.Days != 523 {
		t.Errorf("the lots add up to %d chilled day(s), want 523", tally.Days)
	}
}

func TestBlockingReasons(t *testing.T) {
	chills, _ := newChills(t)

	cases := []struct {
		lotID string
		want  *errs.Coded
	}{
		{"CQ-0001", nil},
		{"CQ-0002", errs.ChillShort},
		{"CQ-0003", nil},
		{"CQ-0007", errs.ChillLong},
		{"CQ-0008", errs.LotScrapped},
		{"CQ-0010", errs.ChillShort},
	}
	for _, tc := range cases {
		err := chills.Blocking(tc.lotID)
		if tc.want == nil {
			if err != nil {
				t.Errorf("%s is held back by %v", tc.lotID, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s is not held back", tc.lotID)
			continue
		}
		if !errors.Is(err, tc.want) {
			t.Errorf("%s is held back by %v, want %v", tc.lotID, err, tc.want)
		}
	}
}

func TestBlockingPutsTheWarmthFirst(t *testing.T) {
	chills, st := newChills(t)

	// A lot that is both short and warm reports the warmth: it is the one that
	// cannot be made good by waiting.
	if err := st.SetChill("CQ-0010", model.Chill{Days: 5, TempDeci: 90}); err != nil {
		t.Fatalf("set the cold storage: %v", err)
	}
	err := chills.Blocking("CQ-0010")
	if err == nil {
		t.Fatalf("the lot is not held back")
	}
	if !errors.Is(err, errs.ChillWarm) {
		t.Errorf("the lot is held back by %v, want warmth", err)
	}
	if !strings.Contains(err.Error(), "9.0℃") {
		t.Errorf("the failure reads %q without the temperature", err.Error())
	}
}

func TestReady(t *testing.T) {
	chills, _ := newChills(t)

	cases := []struct {
		lotID string
		want  bool
	}{
		{"CQ-0001", true},
		{"CQ-0002", false},
		{"CQ-0007", false},
		{"CQ-0008", false},
		{"CQ-0009", true},
	}
	for _, tc := range cases {
		got, err := chills.Ready(tc.lotID)
		if err != nil {
			t.Fatalf("is %s ready: %v", tc.lotID, err)
		}
		if got != tc.want {
			t.Errorf("%s is ready = %v, want %v", tc.lotID, got, tc.want)
		}
	}
}

func TestRefusals(t *testing.T) {
	chills, _ := newChills(t)

	if _, err := chills.Of("CQ-9999"); !errors.Is(err, errs.LotNotFound) {
		t.Errorf("a lot that does not exist gave %v", err)
	}
	if err := chills.Blocking("CQ-9999"); !errors.Is(err, errs.LotNotFound) {
		t.Errorf("a lot that does not exist gave %v", err)
	}
	if _, err := chills.Ready("CQ-9999"); !errors.Is(err, errs.LotNotFound) {
		t.Errorf("a lot that does not exist gave %v", err)
	}
}

func TestVerdictOfALotDirectly(t *testing.T) {
	lot := model.Lot{
		ID: "CQ-0001", Sheets: 10,
		Chill: model.Chill{Days: 45, TempDeci: 32},
	}
	verdict := chill.VerdictOf(lot)
	if !verdict.Ready || verdict.LotID != "CQ-0001" {
		t.Errorf("the verdict = %+v", verdict)
	}
}
