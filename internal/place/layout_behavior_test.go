package place_test

import (
	"testing"

	"cuiqing/internal/model"
	"cuiqing/internal/place"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
)

// A lot with more sheets than one tray holds is cut in half, and a half that is
// still too big is cut again, so the work list grows while it is being walked. These
// tests pin down that every sheet ends up in a tray however many cuts that takes.

// newPlaces builds a place service on the demo data set.
func newPlaces(t *testing.T) (*place.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return place.New(st), st
}

func TestLayoutCoversEverySheetOfARoomThatNeedsCutting(t *testing.T) {
	places, _ := newPlaces(t)

	// The cold store holds a 40 sheet lot and a 30 sheet lot and takes 20 sheets to
	// a tray, so both lots have to be cut: 40 into 20 and 20, and 30 into 15 and 15.
	layout, err := places.Of(seed.ColdRoomID)
	if err != nil {
		t.Fatalf("the layout of %s: %v", seed.ColdRoomID, err)
	}
	if layout.Lots != 2 || layout.Sheets != 70 {
		t.Fatalf("the layout holds %d lot(s) and %d sheet(s), want 2 and 70",
			layout.Lots, layout.Sheets)
	}
	if layout.Covered != 70 {
		t.Fatalf("the trays cover %d of 70 sheet(s): every sheet has to end up in a "+
			"tray, %d are missing", layout.Covered, layout.Missing())
	}
	if !layout.Complete() {
		t.Errorf("the layout is not complete")
	}
	if len(layout.Trays) != 4 {
		t.Fatalf("%d tray(s), want 4: %+v", len(layout.Trays), layout.Trays)
	}
	want := []struct {
		lotID  string
		sheets int
	}{
		{"CQ-0001", 20}, {"CQ-0001", 20}, {"CQ-0002", 15}, {"CQ-0002", 15},
	}
	for i, one := range want {
		got := layout.Trays[i]
		if got.LotID != one.lotID || got.Sheets != one.sheets {
			t.Errorf("tray %d = %s / %d sheet(s), want %s / %d",
				i, got.LotID, got.Sheets, one.lotID, one.sheets)
		}
		if got.Index != i+1 {
			t.Errorf("tray %d is numbered %d", i, got.Index)
		}
	}
}

func TestLayoutCoversARoomWhereOnlyOneLotNeedsCutting(t *testing.T) {
	places, _ := newPlaces(t)

	// The first forcing room holds an 18 sheet lot and a 12 sheet lot and takes 15
	// to a tray, so only the first has to be cut. The lot that already fits is the
	// control: it must come through whatever happens to the other.
	layout, err := places.Of(seed.ForceRoomID)
	if err != nil {
		t.Fatalf("the layout of %s: %v", seed.ForceRoomID, err)
	}
	if layout.Sheets != 30 || layout.Covered != 30 {
		t.Fatalf("the trays cover %d of %d sheet(s), %d are missing",
			layout.Covered, layout.Sheets, layout.Missing())
	}
	if len(layout.Trays) != 3 {
		t.Fatalf("%d tray(s), want 3: %+v", len(layout.Trays), layout.Trays)
	}
	if layout.Trays[0].LotID != "CQ-0003" || layout.Trays[0].Sheets != 9 {
		t.Errorf("tray 0 = %s / %d, want CQ-0003 / 9",
			layout.Trays[0].LotID, layout.Trays[0].Sheets)
	}
	if layout.Trays[2].LotID != "CQ-0004" || layout.Trays[2].Sheets != 12 {
		t.Errorf("tray 2 = %s / %d, want CQ-0004 / 12",
			layout.Trays[2].LotID, layout.Trays[2].Sheets)
	}
}

func TestLayoutCoversARoomWhoseLotAlreadyFits(t *testing.T) {
	places, _ := newPlaces(t)

	// The second cold store holds one 10 sheet lot and takes 20 to a tray, so
	// nothing is cut at all. This is the case that never touches the cutting.
	layout, err := places.Of(seed.WarmColdRoomID)
	if err != nil {
		t.Fatalf("the layout of %s: %v", seed.WarmColdRoomID, err)
	}
	if len(layout.Trays) != 1 || layout.Covered != 10 || layout.Sheets != 10 {
		t.Fatalf("the layout = %d tray(s) covering %d of %d sheet(s)",
			len(layout.Trays), layout.Covered, layout.Sheets)
	}
	if layout.Trays[0].LotID != seed.ScrappedLotID {
		t.Errorf("tray 0 holds %s", layout.Trays[0].LotID)
	}
}

func TestLayoutCoversARoomThatNeedsTwoRoundsOfCutting(t *testing.T) {
	places, st := newPlaces(t)

	// 100 sheets in a room that takes 15 to a tray needs cutting three times over:
	// 100 into 50 and 50, each 50 into 25 and 25, each 25 into 12 and 13.
	room, err := st.Room(seed.EmptyRoomID)
	if err != nil {
		t.Fatalf("the empty room: %v", err)
	}
	big := model.Lot{
		ID: st.NextLotID(), Name: "大批", Variety: seed.VarietyChunlei,
		Sheets: 100, Origin: "东林蚕种场", State: model.LotForcing,
		Chill: model.Chill{Days: 40, TempDeci: 35}, RoomID: room.ID, ForceDay: 3,
	}
	if err := st.PutLot(big); err != nil {
		t.Fatalf("put the big lot: %v", err)
	}

	layout, err := places.Of(room.ID)
	if err != nil {
		t.Fatalf("the layout of %s: %v", room.ID, err)
	}
	if layout.Covered != 100 {
		t.Fatalf("the trays cover %d of 100 sheet(s), %d are missing: cutting has to "+
			"carry on until every piece fits", layout.Covered, layout.Missing())
	}
	if len(layout.Trays) != 8 {
		t.Fatalf("%d tray(s), want 8: %+v", len(layout.Trays), layout.Trays)
	}
	for _, tray := range layout.Trays {
		if tray.Sheets > room.SheetsPerTray {
			t.Errorf("tray %d holds %d sheet(s) but a tray takes %d",
				tray.Index, tray.Sheets, room.SheetsPerTray)
		}
		if tray.Sheets <= 0 {
			t.Errorf("tray %d holds %d sheet(s)", tray.Index, tray.Sheets)
		}
	}
}

func TestLayoutCoversEveryRoomOfTheStation(t *testing.T) {
	places, _ := newPlaces(t)

	rows, err := places.Rooms()
	if err != nil {
		t.Fatalf("every room: %v", err)
	}
	if len(rows) != 6 {
		t.Fatalf("%d room(s), want 6", len(rows))
	}
	want := []struct {
		roomID  string
		lots    int
		trays   int
		sheets  int
		covered int
		full    int
	}{
		{"CQ-C1", 2, 4, 70, 70, 10},
		{"CQ-C2", 1, 1, 10, 10, 3},
		{"CQ-F1", 2, 3, 30, 30, 12},
		{"CQ-F2", 1, 2, 25, 25, 11},
		{"CQ-F3", 1, 2, 16, 16, 16},
		{"CQ-F4", 0, 0, 0, 0, 0},
	}
	for i, one := range want {
		got := rows[i]
		if got.RoomID != one.roomID {
			t.Fatalf("row %d is %s, want %s", i, got.RoomID, one.roomID)
		}
		if got.Lots != one.lots || got.Trays != one.trays {
			t.Errorf("%s holds %d lot(s) in %d tray(s), want %d and %d",
				got.RoomID, got.Lots, got.Trays, one.lots, one.trays)
		}
		if got.Sheets != one.sheets || got.Covered != one.covered {
			t.Errorf("%s: the trays cover %d of %d sheet(s), want %d of %d",
				got.RoomID, got.Covered, got.Sheets, one.covered, one.sheets)
		}
		if got.FullPercent != one.full {
			t.Errorf("%s is %d%% full, want %d%%", got.RoomID, got.FullPercent, one.full)
		}
		if got.Over {
			t.Errorf("%s says it needs more trays than it has", got.RoomID)
		}
	}
}

func TestLayoutCoversTheSameSheetsAsTheTrayCount(t *testing.T) {
	places, st := newPlaces(t)

	// The layout of a room has to agree with the plain arithmetic of how many trays
	// each of its lots needs.
	for _, room := range st.ListRooms(store.RoomFilter{}) {
		layout, err := places.Of(room.ID)
		if err != nil {
			t.Fatalf("the layout of %s: %v", room.ID, err)
		}
		wanted := 0
		for _, lot := range st.LotsIn(room.ID) {
			trays, err := places.TraysFor(lot.ID, room.ID)
			if err != nil {
				t.Fatalf("the trays of %s in %s: %v", lot.ID, room.ID, err)
			}
			wanted += trays
		}
		if len(layout.Trays) != wanted {
			t.Errorf("%s: the layout uses %d tray(s) but its lots need %d",
				room.ID, len(layout.Trays), wanted)
		}
	}
}

func TestLayoutCoversAfterALotIsMovedIn(t *testing.T) {
	places, _ := newPlaces(t)

	// The stored lot holds 22 sheets, so moving it into a room that takes 15 to a
	// tray cuts it into 11 and 11.
	layout, err := places.Move(seed.StoredLotID, seed.EmptyRoomID)
	if err != nil {
		t.Fatalf("move %s into %s: %v", seed.StoredLotID, seed.EmptyRoomID, err)
	}
	if layout.Sheets != 22 || layout.Covered != 22 {
		t.Fatalf("after the move the trays cover %d of %d sheet(s), %d are missing",
			layout.Covered, layout.Sheets, layout.Missing())
	}
	if len(layout.Trays) != 2 {
		t.Fatalf("%d tray(s), want 2: %+v", len(layout.Trays), layout.Trays)
	}
	for _, tray := range layout.Trays {
		if tray.Sheets != 11 {
			t.Errorf("tray %d holds %d sheet(s), want 11", tray.Index, tray.Sheets)
		}
	}
}

func TestLayoutCoversARoomThatFillsUp(t *testing.T) {
	places, st := newPlaces(t)

	// The room that holds nothing has 12 trays and takes 15 sheets each, so a lot of
	// 200 sheets needs 14 trays and does not fit.
	big := model.Lot{
		ID: st.NextLotID(), Name: "特大批", Variety: seed.VarietyJingsu,
		Sheets: 200, Origin: "州河蚕种场", State: model.LotStored,
		Chill: model.Chill{Days: 40, TempDeci: 35},
	}
	if err := st.PutLot(big); err != nil {
		t.Fatalf("put the big lot: %v", err)
	}
	if _, err := places.Move(big.ID, seed.EmptyRoomID); err == nil {
		t.Fatalf("a lot that needs more trays than the room has was moved in")
	}

	// And when it is put in the room anyway the layout has to say so rather than
	// quietly dropping the pieces that do not fit.
	if err := st.SetLotRoom(big.ID, seed.EmptyRoomID); err != nil {
		t.Fatalf("put %s in %s: %v", big.ID, seed.EmptyRoomID, err)
	}
	layout, err := places.Of(seed.EmptyRoomID)
	if err != nil {
		t.Fatalf("the layout of %s: %v", seed.EmptyRoomID, err)
	}
	if layout.Covered != 200 {
		t.Fatalf("the trays cover %d of 200 sheet(s), %d are missing",
			layout.Covered, layout.Missing())
	}
	if !layout.Over {
		t.Errorf("the layout uses %d of %d tray(s) but does not say it is over",
			len(layout.Trays), layout.TraysAvailable)
	}
}

func TestLayoutCoversIsStableAcrossCalls(t *testing.T) {
	places, _ := newPlaces(t)

	first, err := places.Of(seed.ColdRoomID)
	if err != nil {
		t.Fatalf("the first layout: %v", err)
	}
	for round := 0; round < 3; round++ {
		again, err := places.Of(seed.ColdRoomID)
		if err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		if len(again.Trays) != len(first.Trays) || again.Covered != first.Covered {
			t.Fatalf("round %d gave %d tray(s) covering %d, first gave %d covering %d",
				round, len(again.Trays), again.Covered,
				len(first.Trays), first.Covered)
		}
		for i := range first.Trays {
			if again.Trays[i] != first.Trays[i] {
				t.Errorf("round %d tray %d = %+v, first = %+v",
					round, i, again.Trays[i], first.Trays[i])
			}
		}
	}
}

func TestLayoutCoversTraysPerLot(t *testing.T) {
	places, _ := newPlaces(t)

	cases := []struct {
		lotID  string
		roomID string
		want   int
	}{
		{"CQ-0001", seed.ColdRoomID, 2},
		{"CQ-0002", seed.ColdRoomID, 2},
		{"CQ-0003", seed.ForceRoomID, 2},
		{"CQ-0004", seed.ForceRoomID, 1},
		{"CQ-0005", seed.DampRoomID, 2},
		{"CQ-0009", seed.BlindRoomID, 2},
		{seed.StoredLotID, seed.EmptyRoomID, 2},
	}
	for _, tc := range cases {
		got, err := places.TraysFor(tc.lotID, tc.roomID)
		if err != nil {
			t.Fatalf("the trays of %s in %s: %v", tc.lotID, tc.roomID, err)
		}
		if got != tc.want {
			t.Errorf("%s in %s needs %d tray(s), want %d",
				tc.lotID, tc.roomID, got, tc.want)
		}
	}
}

func TestLayoutCoversRefusals(t *testing.T) {
	places, _ := newPlaces(t)

	if _, err := places.Of("CQ-R9"); err == nil {
		t.Error("the layout of a room that does not exist was handed out")
	}
	if _, err := places.TraysFor("CQ-9999", seed.ColdRoomID); err == nil {
		t.Error("the trays of a lot that does not exist were counted")
	}
	if _, err := places.TraysFor("CQ-0001", "CQ-R9"); err == nil {
		t.Error("the trays of a room that does not exist were counted")
	}
	if _, err := places.Move(seed.ScrappedLotID, seed.ForceRoomID); err == nil {
		t.Error("a lot that was thrown out was moved")
	}
	if _, err := places.Move("CQ-0003", seed.ColdRoomID); err == nil {
		t.Error("a lot that is being forced was moved into a cold store")
	}
}
