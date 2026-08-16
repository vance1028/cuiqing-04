package sweep_test

import (
	"context"
	"sync"
	"testing"

	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/probe"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
	"cuiqing/internal/sweep"
)

// The rooms of a round are walked side by side and a wait group holds the round open
// until the last of them is finished. These tests pin down that a round comes back
// whatever mix of rooms the station has, including rooms that hold nothing and are
// passed over.

// newSweeps builds a sweep service on the demo data set.
func newSweeps(t *testing.T) (*sweep.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return sweep.New(st, probe.New(st)), st
}

func TestRoundCountsTheDemoStation(t *testing.T) {
	sweeps, _ := newSweeps(t)

	round, err := sweeps.Round(context.Background())
	if err != nil {
		t.Fatalf("a round of the demo station: %v", err)
	}
	if len(round.Rooms) != 6 {
		t.Fatalf("%d room(s) in the round, want 6", len(round.Rooms))
	}
	if round.Looked != 5 || round.Skipped != 1 {
		t.Fatalf("the round looked at %d room(s) and passed over %d, want 5 and 1",
			round.Looked, round.Skipped)
	}
	if round.Failed != 3 || round.OffTarget != 4 {
		t.Errorf("the round = %d failed / %d off target, want 3 and 4",
			round.Failed, round.OffTarget)
	}
	if round.Lots != 7 || round.Sheets != 151 {
		t.Errorf("the round covered %d lot(s) and %d sheet(s), want 7 and 151",
			round.Lots, round.Sheets)
	}
	if round.Clean() {
		t.Errorf("the round says it is clean")
	}
}

func TestRoundCountsARoomThatHoldsNothing(t *testing.T) {
	sweeps, _ := newSweeps(t)

	// The fourth forcing room holds nothing, so it is passed over. A round with such
	// a room in it still has to come back.
	round, err := sweeps.Round(context.Background())
	if err != nil {
		t.Fatalf("a round: %v", err)
	}
	var empty *sweep.RoomResult
	for i := range round.Rooms {
		if round.Rooms[i].RoomID == seed.EmptyRoomID {
			empty = &round.Rooms[i]
		}
	}
	if empty == nil {
		t.Fatalf("%s is not in the round", seed.EmptyRoomID)
	}
	if !empty.Skipped {
		t.Errorf("%s holds nothing but was not passed over", seed.EmptyRoomID)
	}
	if empty.Lots != 0 || empty.Sheets != 0 {
		t.Errorf("the room that was passed over = %+v", *empty)
	}
	if empty.Code != "" {
		t.Errorf("the room that was passed over failed with %q", empty.Code)
	}
}

func TestRoundCountsAStationWhereEveryRoomHoldsNothing(t *testing.T) {
	sweeps, st := newSweeps(t)

	// Take every lot off the shelves and every one of the six rooms is passed over.
	for _, lot := range st.ListLots(store.LotFilter{}) {
		if lot.RoomID == "" {
			continue
		}
		if err := st.SetLotRoom(lot.ID, ""); err != nil {
			t.Fatalf("take %s off the shelf: %v", lot.ID, err)
		}
	}

	round, err := sweeps.Round(context.Background())
	if err != nil {
		t.Fatalf("a round of an empty station: %v", err)
	}
	if round.Skipped != 6 || round.Looked != 0 {
		t.Fatalf("the round looked at %d room(s) and passed over %d, want 0 and 6",
			round.Looked, round.Skipped)
	}
	if round.Failed != 0 || round.OffTarget != 0 {
		t.Errorf("the round = %d failed / %d off target", round.Failed, round.OffTarget)
	}
	if !round.Clean() {
		t.Errorf("a round that looked at nothing is not clean")
	}
}

func TestRoundCountsAStationWhereEveryRoomHoldsSomething(t *testing.T) {
	sweeps, st := newSweeps(t)

	// Put the stored lot in the room that was empty and nothing is passed over.
	if err := st.SetLotRoom(seed.StoredLotID, seed.EmptyRoomID); err != nil {
		t.Fatalf("put %s in %s: %v", seed.StoredLotID, seed.EmptyRoomID, err)
	}
	round, err := sweeps.Round(context.Background())
	if err != nil {
		t.Fatalf("a round: %v", err)
	}
	if round.Skipped != 0 || round.Looked != 6 {
		t.Fatalf("the round looked at %d room(s) and passed over %d, want 6 and 0",
			round.Looked, round.Skipped)
	}
	if round.Lots != 8 || round.Sheets != 173 {
		t.Errorf("the round covered %d lot(s) and %d sheet(s), want 8 and 173",
			round.Lots, round.Sheets)
	}
}

func TestRoundCountsSeveralRoundsInARow(t *testing.T) {
	sweeps, _ := newSweeps(t)

	for round := 0; round < 5; round++ {
		got, err := sweeps.Round(context.Background())
		if err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		if got.Looked != 5 || got.Skipped != 1 {
			t.Fatalf("round %d looked at %d room(s) and passed over %d",
				round, got.Looked, got.Skipped)
		}
	}
	totals := sweeps.Sum()
	if totals.Rounds != 5 || totals.Walked != 25 || totals.Skipped != 5 {
		t.Errorf("the totals = %+v, want 5 rounds / 25 walked / 5 skipped", totals)
	}
}

func TestRoundCountsRoundsFromSeveralGoroutines(t *testing.T) {
	sweeps, _ := newSweeps(t)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := sweeps.Round(context.Background()); err != nil {
				t.Errorf("a round: %v", err)
			}
		}()
	}
	wg.Wait()

	totals := sweeps.Sum()
	if totals.Rounds != 8 {
		t.Errorf("%d round(s) were counted, want 8", totals.Rounds)
	}
	if totals.Walked != 40 || totals.Skipped != 8 {
		t.Errorf("the totals = %+v, want 40 walked / 8 skipped", totals)
	}
}

func TestRoundCountsTheRoomsThatFailed(t *testing.T) {
	sweeps, _ := newSweeps(t)

	round, err := sweeps.Round(context.Background())
	if err != nil {
		t.Fatalf("a round: %v", err)
	}
	want := map[string]errs.Code{
		"CQ-C1": "",
		"CQ-C2": errs.CodeTempOutOfBand,
		"CQ-F1": "",
		"CQ-F2": errs.CodeHumidityOutOfBand,
		"CQ-F3": errs.CodeSensorGone,
		"CQ-F4": "",
	}
	for _, one := range round.Rooms {
		if got, ok := want[one.RoomID]; !ok || one.Code != got {
			t.Errorf("%s came back with %q, want %q", one.RoomID, one.Code, got)
		}
	}
}

func TestRoundCountsHowFarARoomIsOffTarget(t *testing.T) {
	sweeps, _ := newSweeps(t)

	round, err := sweeps.Round(context.Background())
	if err != nil {
		t.Fatalf("a round: %v", err)
	}
	for _, one := range round.Rooms {
		switch one.RoomID {
		case seed.ForceRoomID:
			// The room reads 22.8℃ and its warmest lot is on day 7, which asks for
			// 25.2℃, so it is 2.4℃ short.
			if one.OffTarget != -24 || one.OnTarget {
				t.Errorf("%s is %d off target and says %v",
					one.RoomID, one.OffTarget, one.OnTarget)
			}
			if one.Lots != 2 || one.Sheets != 30 {
				t.Errorf("%s holds %d lot(s) and %d sheet(s)",
					one.RoomID, one.Lots, one.Sheets)
			}
		case seed.ColdRoomID:
			if !one.OnTarget {
				t.Errorf("%s reads %s and is not on target", one.RoomID, one.TempLabel)
			}
			if one.TempDeci != 32 || one.HumidityPercent != 60 {
				t.Errorf("%s read %d and %d%%",
					one.RoomID, one.TempDeci, one.HumidityPercent)
			}
		}
	}
}

func TestRoundCountsAfterTheRoomsAreBroughtOnTarget(t *testing.T) {
	sweeps, st := newSweeps(t)

	// Bring every room into its band, fix the sensor that is gone, and a round comes
	// back clean apart from the one room that holds nothing.
	if err := st.SetRoomClimate(seed.WarmColdRoomID, 40, 62); err != nil {
		t.Fatalf("cool %s: %v", seed.WarmColdRoomID, err)
	}
	if err := st.SetRoomClimate(seed.DampRoomID, 252, 82); err != nil {
		t.Fatalf("dry %s: %v", seed.DampRoomID, err)
	}
	if err := st.SetSensor(seed.BlindRoomID, model.SensorOK); err != nil {
		t.Fatalf("fix the sensor of %s: %v", seed.BlindRoomID, err)
	}
	if err := st.SetRoomClimate(seed.ForceRoomID, 252, 80); err != nil {
		t.Fatalf("warm %s: %v", seed.ForceRoomID, err)
	}
	if err := st.SetForceDay("CQ-0009", 9); err != nil {
		t.Fatalf("set the day of CQ-0009: %v", err)
	}

	round, err := sweeps.Round(context.Background())
	if err != nil {
		t.Fatalf("a round: %v", err)
	}
	if round.Failed != 0 {
		t.Errorf("%d room(s) failed: %+v", round.Failed, round.Rooms)
	}
	if round.Skipped != 1 {
		t.Errorf("%d room(s) were passed over, want 1", round.Skipped)
	}
}

func TestRoundCountsAreResetOnRequest(t *testing.T) {
	sweeps, _ := newSweeps(t)

	if _, err := sweeps.Round(context.Background()); err != nil {
		t.Fatalf("a round: %v", err)
	}
	sweeps.Reset()
	totals := sweeps.Sum()
	if totals.Rounds != 0 || totals.Walked != 0 || totals.Skipped != 0 {
		t.Errorf("the totals after a reset = %+v", totals)
	}
	if _, err := sweeps.Round(context.Background()); err != nil {
		t.Fatalf("a round after the reset: %v", err)
	}
	totals = sweeps.Sum()
	if totals.Rounds != 1 || totals.Walked != 5 || totals.Skipped != 1 {
		t.Errorf("the totals after one more round = %+v", totals)
	}
}

func TestRoundCountsRefusals(t *testing.T) {
	sweeps, _ := newSweeps(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := sweeps.Round(ctx); err == nil {
		t.Error("a round was walked for a caller that is gone")
	}
}
