package card_test

import (
	"strings"
	"testing"

	"cuiqing/internal/card"
	"cuiqing/internal/chill"
	"cuiqing/internal/model"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
)

// Only some lots are given an acid bath, so the bath record on a lot is optional.
// These tests pin down that a card of a lot that was never bathed still prints, with
// the bath shown as absent.

// newCards builds a card service on the demo data set.
func newCards(t *testing.T) (*card.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return card.New(st, chill.New(st)), st
}

func TestBathRecordOfALotThatWasNeverBathed(t *testing.T) {
	cards, _ := newCards(t)

	one, err := cards.Of(seed.PlainLotID)
	if err != nil {
		t.Fatalf("the card of %s: %v", seed.PlainLotID, err)
	}
	if one.Bath.Given {
		t.Fatalf("%s was never bathed but its card says it was", seed.PlainLotID)
	}
	if one.Bath.Minutes != 0 || one.Bath.Gravity != 0 || one.Bath.TempDeci != 0 {
		t.Errorf("the bath of an unbathed lot = %+v", one.Bath)
	}
	if one.Bath.Label != "未浸酸" {
		t.Errorf("the bath line reads %q, want 未浸酸", one.Bath.Label)
	}
	if one.LotID != seed.PlainLotID || one.Sheets != 40 {
		t.Errorf("the card = %s / %d sheet(s)", one.LotID, one.Sheets)
	}
}

func TestBathRecordOfEveryUnbathedLot(t *testing.T) {
	cards, st := newCards(t)

	unbathed := st.ListLots(store.LotFilter{Acided: "no"})
	if len(unbathed) != 6 {
		t.Fatalf("%d unbathed lot(s), want 6", len(unbathed))
	}
	for _, lot := range unbathed {
		one, err := cards.Of(lot.ID)
		if err != nil {
			t.Fatalf("the card of %s: %v", lot.ID, err)
		}
		if one.Bath.Given {
			t.Errorf("%s was never bathed but its card says it was", lot.ID)
		}
		if one.Bath.Label != "未浸酸" {
			t.Errorf("%s: the bath line reads %q", lot.ID, one.Bath.Label)
		}
		if one.Bath.GravityLabel != "" {
			t.Errorf("%s: an unbathed lot prints a gravity of %q",
				lot.ID, one.Bath.GravityLabel)
		}
	}
}

func TestBathRecordOfABathedLot(t *testing.T) {
	cards, _ := newCards(t)

	one, err := cards.Of(seed.BathedLotID)
	if err != nil {
		t.Fatalf("the card of %s: %v", seed.BathedLotID, err)
	}
	if !one.Bath.Given {
		t.Fatalf("%s was bathed but its card says it was not", seed.BathedLotID)
	}
	if one.Bath.Minutes != 6 || one.Bath.Gravity != 1092 || one.Bath.TempDeci != 478 {
		t.Errorf("the bath = %+v, want 6 minute(s) / 1092 / 478", one.Bath)
	}
	if one.Bath.GravityLabel != "1.092" {
		t.Errorf("the gravity prints as %q, want 1.092", one.Bath.GravityLabel)
	}
	if one.Bath.TempLabel != "47.8℃" {
		t.Errorf("the bath temperature prints as %q", one.Bath.TempLabel)
	}
	if !strings.Contains(one.Bath.Label, "浸酸 6 分钟") {
		t.Errorf("the bath line reads %q", one.Bath.Label)
	}
}

func TestBathRecordOfEveryLotOnTheBooks(t *testing.T) {
	cards, _ := newCards(t)

	all, err := cards.All()
	if err != nil {
		t.Fatalf("every card: %v", err)
	}
	if len(all) != 10 {
		t.Fatalf("%d card(s), want 10", len(all))
	}
	bathed := 0
	for _, one := range all {
		if one.Bath.Label == "" {
			t.Errorf("%s prints nothing on its bath line", one.LotID)
		}
		if one.Bath.Given {
			bathed++
			if one.Bath.Minutes <= 0 {
				t.Errorf("%s was bathed for %d minute(s)", one.LotID, one.Bath.Minutes)
			}
		}
	}
	if bathed != 4 {
		t.Errorf("%d bathed lot(s), want 4", bathed)
	}
}

func TestBathRecordOfALotWhoseBathWasTakenOff(t *testing.T) {
	cards, st := newCards(t)

	// A bath record can be taken off a lot again, and the card still has to print.
	if err := st.SetAcid(seed.BathedLotID, nil); err != nil {
		t.Fatalf("take the bath off %s: %v", seed.BathedLotID, err)
	}
	one, err := cards.Of(seed.BathedLotID)
	if err != nil {
		t.Fatalf("the card of %s: %v", seed.BathedLotID, err)
	}
	if one.Bath.Given || one.Bath.Minutes != 0 {
		t.Errorf("the bath of a lot whose record was taken off = %+v", one.Bath)
	}
	if one.Bath.Label != "未浸酸" {
		t.Errorf("the bath line reads %q", one.Bath.Label)
	}
}

func TestBathRecordOfANewLotThatWasNeverBathed(t *testing.T) {
	cards, st := newCards(t)

	fresh := model.Lot{
		ID:      st.NextLotID(),
		Name:    "十一号批",
		Variety: seed.VarietyChunlei,
		Sheets:  8,
		Origin:  "东林蚕种场",
		State:   model.LotStored,
	}
	if err := st.PutLot(fresh); err != nil {
		t.Fatalf("open a fresh lot: %v", err)
	}
	one, err := cards.Of(fresh.ID)
	if err != nil {
		t.Fatalf("the card of %s: %v", fresh.ID, err)
	}
	if one.Bath.Given {
		t.Errorf("a fresh lot's card says it was bathed")
	}
	if one.LotID != "CQ-0011" {
		t.Errorf("the fresh lot is %s, want CQ-0011", one.LotID)
	}
	if one.Eggs != 8*model.EggsPerSheet {
		t.Errorf("the fresh lot holds %d egg(s)", one.Eggs)
	}
}

func TestBathRecordTallies(t *testing.T) {
	cards, _ := newCards(t)

	tally, err := cards.BathTallies()
	if err != nil {
		t.Fatalf("the bath tally: %v", err)
	}
	if tally.Lots != 10 || tally.Bathed != 4 || tally.Plain != 6 {
		t.Fatalf("the bath tally = %+v, want 10 / 4 / 6", tally)
	}
	// 5 + 6 + 5 + 7 minutes.
	if tally.Minutes != 23 {
		t.Errorf("the baths add up to %d minute(s), want 23", tally.Minutes)
	}
	// (1075 + 1092 + 1083 + 1100) / 4.
	if tally.MeanGravity != 1087 {
		t.Errorf("the mean gravity is %d, want 1087", tally.MeanGravity)
	}
}

func TestBathRecordListsOnlyTheBathedLots(t *testing.T) {
	cards, _ := newCards(t)

	bathed, err := cards.Bathed()
	if err != nil {
		t.Fatalf("the bathed cards: %v", err)
	}
	if len(bathed) != 4 {
		t.Fatalf("%d bathed card(s), want 4", len(bathed))
	}
	want := []string{"CQ-0002", "CQ-0004", "CQ-0006", "CQ-0009"}
	for i, one := range bathed {
		if one.LotID != want[i] {
			t.Errorf("bathed card %d is %s, want %s", i, one.LotID, want[i])
		}
		if !one.Bath.Given {
			t.Errorf("%s is on the bathed list but its card says it was not bathed",
				one.LotID)
		}
	}
}

func TestBathRecordDoesNotDisturbTheRestOfTheCard(t *testing.T) {
	cards, _ := newCards(t)

	// A card of an unbathed lot still carries everything else: the cold storage
	// verdict, the forcing day, the shelf and the hatch rate.
	one, err := cards.Of(seed.GreenedLotID)
	if err != nil {
		t.Fatalf("the card of %s: %v", seed.GreenedLotID, err)
	}
	if one.Bath.Given {
		t.Fatalf("%s was never bathed but its card says it was", seed.GreenedLotID)
	}
	if one.Chill.Days != 75 || !one.Chill.Ready {
		t.Errorf("the cold storage half = %+v", one.Chill)
	}
	if one.ForceDay != 10 || one.Stage != model.StageGreen || one.Shelf != 2 {
		t.Errorf("the forcing half = day %d / %q / shelf %d",
			one.ForceDay, one.Stage, one.Shelf)
	}
	if one.DaysLeft != 1 || one.Progress != 90 {
		t.Errorf("the card says %d day(s) left and %d%%", one.DaysLeft, one.Progress)
	}
	if one.GreenPercent != 88 || one.HatchPercent != 0 || one.HatchBand != "none" {
		t.Errorf("the hatch half = %d%% green / %d%% hatched / %q",
			one.GreenPercent, one.HatchPercent, one.HatchBand)
	}
}

func TestBathRecordRefusals(t *testing.T) {
	cards, _ := newCards(t)

	if _, err := cards.Of("CQ-9999"); err == nil {
		t.Error("the card of a lot that does not exist was handed out")
	}
	if _, err := cards.Of(""); err == nil {
		t.Error("the card of no lot at all was handed out")
	}
}
