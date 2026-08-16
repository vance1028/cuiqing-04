package seed_test

import (
	"testing"

	"cuiqing/internal/model"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
)

func TestLoadWritesTheWholeSet(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}

	lots := st.ListLots(store.LotFilter{})
	if len(lots) != 10 {
		t.Fatalf("%d lot(s), want 10", len(lots))
	}
	rooms := st.ListRooms(store.RoomFilter{})
	if len(rooms) != 6 {
		t.Fatalf("%d room(s), want 6", len(rooms))
	}
}

func TestLoadRefusesANilStore(t *testing.T) {
	if err := seed.Load(nil); err == nil {
		t.Error("a nil store was accepted")
	}
}

func TestTheSetAddsUp(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}

	sheets, eggs, bathed := 0, 0, 0
	states := map[model.LotState]int{}
	for _, lot := range st.ListLots(store.LotFilter{}) {
		sheets += lot.Sheets
		eggs += lot.Eggs()
		if lot.Acided() {
			bathed++
		}
		states[lot.State]++
	}
	if sheets != 208 {
		t.Errorf("the lots hold %d sheet(s), want 208", sheets)
	}
	if eggs != 5200000 {
		t.Errorf("the lots hold %d egg(s), want 5200000", eggs)
	}
	if bathed != 4 {
		t.Errorf("%d lot(s) were bathed, want 4", bathed)
	}
	want := map[model.LotState]int{
		model.LotStored:   1,
		model.LotChilled:  2,
		model.LotForcing:  3,
		model.LotGreened:  1,
		model.LotHatched:  2,
		model.LotScrapped: 1,
	}
	for state, count := range want {
		if states[state] != count {
			t.Errorf("%d lot(s) are %s, want %d", states[state], state, count)
		}
	}
}

func TestTheSetCoversEveryChillVerdict(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}

	short, long, warm, ready := 0, 0, 0, 0
	for _, lot := range st.ListLots(store.LotFilter{}) {
		switch {
		case lot.ChillWarm():
			warm++
		case lot.ChillShort():
			short++
		case lot.ChillLong():
			long++
		}
		if lot.ChillOK() {
			ready++
		}
	}
	if short != 2 || long != 1 || warm != 1 || ready != 6 {
		t.Errorf("the set has %d short / %d long / %d warm / %d ready",
			short, long, warm, ready)
	}
}

func TestTheSetCoversEverySensorState(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}

	states := map[model.SensorState]int{}
	kinds := map[model.RoomKind]int{}
	trays := 0
	for _, room := range st.ListRooms(store.RoomFilter{}) {
		states[room.Sensor]++
		kinds[room.Kind]++
		trays += room.Trays
	}
	for _, state := range model.SensorStates() {
		if states[state] == 0 {
			t.Errorf("no room has a %s sensor", state)
		}
	}
	if kinds[model.RoomCold] != 2 || kinds[model.RoomForce] != 4 {
		t.Errorf("%d cold store(s) and %d forcing room(s)",
			kinds[model.RoomCold], kinds[model.RoomForce])
	}
	if trays != 136 {
		t.Errorf("the rooms hold %d tray(s), want 136", trays)
	}
}

func TestTheSetHasOneRoomThatHoldsNothing(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}

	empty := 0
	for _, room := range st.ListRooms(store.RoomFilter{}) {
		if len(st.LotsIn(room.ID)) == 0 {
			empty++
			if room.ID != seed.EmptyRoomID {
				t.Errorf("%s holds nothing but is not the named empty room", room.ID)
			}
		}
	}
	if empty != 1 {
		t.Errorf("%d room(s) hold nothing, want 1", empty)
	}
}

func TestTheNamedLotsAreWhatTheirNamesSay(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}

	plain, err := st.Lot(seed.PlainLotID)
	if err != nil {
		t.Fatalf("the plain lot: %v", err)
	}
	if plain.Acided() {
		t.Errorf("%s is named as unbathed but carries a bath record", seed.PlainLotID)
	}

	bathed, err := st.Lot(seed.BathedLotID)
	if err != nil {
		t.Fatalf("the bathed lot: %v", err)
	}
	if !bathed.Acided() {
		t.Errorf("%s is named as bathed but carries no bath record", seed.BathedLotID)
	}

	short, _ := st.Lot(seed.ShortChillLotID)
	if !short.ChillShort() {
		t.Errorf("%s is named as short but is not", seed.ShortChillLotID)
	}
	long, _ := st.Lot(seed.LongChillLotID)
	if !long.ChillLong() {
		t.Errorf("%s is named as long but is not", seed.LongChillLotID)
	}
	scrapped, _ := st.Lot(seed.ScrappedLotID)
	if scrapped.Alive() {
		t.Errorf("%s is named as scrapped but is alive", seed.ScrappedLotID)
	}
	greened, _ := st.Lot(seed.GreenedLotID)
	if greened.State != model.LotGreened || greened.GreenPercent == 0 {
		t.Errorf("%s = %s / %d%% green", seed.GreenedLotID,
			greened.State, greened.GreenPercent)
	}
	hatched, _ := st.Lot(seed.HatchedLotID)
	if hatched.HatchPercent != 96 {
		t.Errorf("%s hatched at %d%%", seed.HatchedLotID, hatched.HatchPercent)
	}
	stored, _ := st.Lot(seed.StoredLotID)
	if stored.State != model.LotStored || stored.RoomID != "" {
		t.Errorf("%s = %s in %q", seed.StoredLotID, stored.State, stored.RoomID)
	}
}

func TestTheNamedRoomsAreWhatTheirNamesSay(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}

	cold, err := st.Room(seed.ColdRoomID)
	if err != nil {
		t.Fatalf("the cold store: %v", err)
	}
	if cold.Sensor != model.SensorBusy || !cold.TempOK() {
		t.Errorf("%s = %s / temp ok %v", seed.ColdRoomID, cold.Sensor, cold.TempOK())
	}
	warm, _ := st.Room(seed.WarmColdRoomID)
	if warm.Sensor != model.SensorBusy || warm.TempOK() {
		t.Errorf("%s = %s / temp ok %v", seed.WarmColdRoomID, warm.Sensor, warm.TempOK())
	}
	force, _ := st.Room(seed.ForceRoomID)
	if force.Sensor != model.SensorOK || !force.TempOK() || !force.HumidityOK() {
		t.Errorf("%s = %+v", seed.ForceRoomID, force)
	}
	damp, _ := st.Room(seed.DampRoomID)
	if damp.HumidityOK() {
		t.Errorf("%s is named as damp but its humidity is inside its band", seed.DampRoomID)
	}
	blind, _ := st.Room(seed.BlindRoomID)
	if blind.Answers() {
		t.Errorf("%s is named as blind but answers", seed.BlindRoomID)
	}
}

func TestTheNextIdentifierCarriesOn(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	if got := st.NextLotID(); got != "CQ-0011" {
		t.Errorf("the next identifier is %s, want CQ-0011", got)
	}
}

func TestLoadIsIdempotent(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("the first load: %v", err)
	}
	if err := seed.Load(st); err != nil {
		t.Fatalf("the second load: %v", err)
	}
	if got := len(st.ListLots(store.LotFilter{})); got != 10 {
		t.Errorf("%d lot(s) after loading twice, want 10", got)
	}
	if got := len(st.ListRooms(store.RoomFilter{})); got != 6 {
		t.Errorf("%d room(s) after loading twice, want 6", got)
	}
}

func TestTheExportedSetMatchesWhatWasLoaded(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	if got := len(seed.Lots()); got != 10 {
		t.Errorf("the exported set has %d lot(s)", got)
	}
	if got := len(seed.Rooms()); got != 6 {
		t.Errorf("the exported set has %d room(s)", got)
	}
	for _, lot := range seed.Lots() {
		stored, err := st.Lot(lot.ID)
		if err != nil {
			t.Fatalf("%s was not loaded: %v", lot.ID, err)
		}
		if stored.Sheets != lot.Sheets || stored.State != lot.State {
			t.Errorf("%s was loaded as %+v", lot.ID, stored)
		}
	}
}

func TestEveryLotSitsInARoomThatExists(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	for _, lot := range st.ListLots(store.LotFilter{}) {
		if lot.RoomID == "" {
			continue
		}
		if _, err := st.Room(lot.RoomID); err != nil {
			t.Errorf("%s sits in %s, which is not on the plan", lot.ID, lot.RoomID)
		}
	}
}
