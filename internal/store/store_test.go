package store_test

import (
	"errors"
	"sync"
	"testing"

	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/store"
)

// aLot builds a workable lot.
func aLot(id string) model.Lot {
	return model.Lot{
		ID: id, Name: "批", Variety: "春蕾×镇珠", Sheets: 20,
		Origin: "东林蚕种场", State: model.LotStored,
		Chill: model.Chill{Days: 40, TempDeci: 32},
	}
}

// aRoom builds a workable room.
func aRoom(id string, kind model.RoomKind) model.Room {
	room := model.Room{
		ID: id, Name: "间", Kind: kind, Trays: 20, SheetsPerTray: 15,
		HumidityPercent: 80, Sensor: model.SensorOK,
	}
	if kind == model.RoomCold {
		room.TempDeci = 32
	} else {
		room.TempDeci = 228
	}
	return room
}

func TestPutAndReadALot(t *testing.T) {
	st := store.New()
	lot := aLot("CQ-0001")
	lot.Acid = &model.Acid{Minutes: 5, Gravity: 1075, TempDeci: 460}
	if err := st.PutLot(lot); err != nil {
		t.Fatalf("put a lot: %v", err)
	}

	got, err := st.Lot("CQ-0001")
	if err != nil {
		t.Fatalf("read the lot: %v", err)
	}
	if got.ID != "CQ-0001" || got.Sheets != 20 {
		t.Errorf("the lot = %+v", got)
	}
	if got.Acid == lot.Acid {
		t.Errorf("the store handed back the caller's own bath record")
	}
	got.Acid.Minutes = 99
	again, err := st.Lot("CQ-0001")
	if err != nil {
		t.Fatalf("read the lot again: %v", err)
	}
	if again.Acid.Minutes != 5 {
		t.Errorf("changing what a reader got changed the store: %d", again.Acid.Minutes)
	}
}

func TestPutLotRefusals(t *testing.T) {
	st := store.New()
	cases := []struct {
		name string
		lot  model.Lot
	}{
		{"no identifier", model.Lot{Sheets: 10, State: model.LotStored}},
		{"no sheets", model.Lot{ID: "CQ-0001", State: model.LotStored}},
		{"negative sheets", model.Lot{ID: "CQ-0001", Sheets: -1, State: model.LotStored}},
		{"unknown state", model.Lot{ID: "CQ-0001", Sheets: 10, State: "frozen"}},
		{"negative chilled days", model.Lot{ID: "CQ-0001", Sheets: 10,
			State: model.LotStored, Chill: model.Chill{Days: -1}}},
		{"forcing day out of range", model.Lot{ID: "CQ-0001", Sheets: 10,
			State: model.LotStored, ForceDay: model.ForceDays + 1}},
		{"green share out of range", model.Lot{ID: "CQ-0001", Sheets: 10,
			State: model.LotStored, GreenPercent: 101}},
		{"hatch share out of range", model.Lot{ID: "CQ-0001", Sheets: 10,
			State: model.LotStored, HatchPercent: -5}},
		{"a bath with no length", model.Lot{ID: "CQ-0001", Sheets: 10,
			State: model.LotStored, Acid: &model.Acid{Gravity: 1075}}},
	}
	for _, tc := range cases {
		if err := st.PutLot(tc.lot); err == nil {
			t.Errorf("%s was accepted", tc.name)
		} else if !errors.Is(err, errs.BadRequest) {
			t.Errorf("%s was refused with %v", tc.name, err)
		}
	}
}

func TestReadALotThatDoesNotExist(t *testing.T) {
	st := store.New()
	if _, err := st.Lot("CQ-9999"); !errors.Is(err, errs.LotNotFound) {
		t.Errorf("a lot that does not exist came back with %v", err)
	}
}

func TestListLotsIsSortedAndFiltered(t *testing.T) {
	st := store.New()
	if err := st.PutRoom(aRoom("CQ-C1", model.RoomCold)); err != nil {
		t.Fatalf("put a room: %v", err)
	}
	for _, id := range []string{"CQ-0003", "CQ-0001", "CQ-0002"} {
		lot := aLot(id)
		if id == "CQ-0002" {
			lot.State = model.LotChilled
			lot.RoomID = "CQ-C1"
			lot.Acid = &model.Acid{Minutes: 5, Gravity: 1075, TempDeci: 460}
			lot.Variety = "菁松×皓月"
		}
		if err := st.PutLot(lot); err != nil {
			t.Fatalf("put %s: %v", id, err)
		}
	}

	all := st.ListLots(store.LotFilter{})
	if len(all) != 3 {
		t.Fatalf("%d lot(s), want 3", len(all))
	}
	for i, want := range []string{"CQ-0001", "CQ-0002", "CQ-0003"} {
		if all[i].ID != want {
			t.Errorf("lot %d is %s, want %s", i, all[i].ID, want)
		}
	}

	cases := []struct {
		name   string
		filter store.LotFilter
		want   int
	}{
		{"by state", store.LotFilter{State: model.LotChilled}, 1},
		{"by another state", store.LotFilter{State: model.LotStored}, 2},
		{"by room", store.LotFilter{RoomID: "CQ-C1"}, 1},
		{"by variety", store.LotFilter{Variety: "菁松×皓月"}, 1},
		{"bathed", store.LotFilter{Acided: "yes"}, 1},
		{"not bathed", store.LotFilter{Acided: "no"}, 2},
		{"a nonsense acid filter", store.LotFilter{Acided: "maybe"}, 3},
		{"two at once", store.LotFilter{State: model.LotChilled, Acided: "yes"}, 1},
		{"two that disagree", store.LotFilter{State: model.LotStored, Acided: "yes"}, 0},
	}
	for _, tc := range cases {
		if got := len(st.ListLots(tc.filter)); got != tc.want {
			t.Errorf("%s gave %d lot(s), want %d", tc.name, got, tc.want)
		}
	}
}

func TestSettersOnALot(t *testing.T) {
	st := store.New()
	if err := st.PutRoom(aRoom("CQ-F1", model.RoomForce)); err != nil {
		t.Fatalf("put a room: %v", err)
	}
	if err := st.PutLot(aLot("CQ-0001")); err != nil {
		t.Fatalf("put a lot: %v", err)
	}

	if err := st.SetLotState("CQ-0001", model.LotForcing); err != nil {
		t.Fatalf("set the state: %v", err)
	}
	if err := st.SetLotRoom("CQ-0001", "CQ-F1"); err != nil {
		t.Fatalf("set the room: %v", err)
	}
	if err := st.SetForceDay("CQ-0001", 5); err != nil {
		t.Fatalf("set the day: %v", err)
	}
	if err := st.SetGreen("CQ-0001", 60); err != nil {
		t.Fatalf("set the green share: %v", err)
	}
	if err := st.SetHatch("CQ-0001", 93); err != nil {
		t.Fatalf("set the hatch share: %v", err)
	}
	if err := st.SetChill("CQ-0001", model.Chill{Days: 55, TempDeci: 38}); err != nil {
		t.Fatalf("set the cold storage: %v", err)
	}
	if err := st.SetAcid("CQ-0001", &model.Acid{Minutes: 6, Gravity: 1092, TempDeci: 478}); err != nil {
		t.Fatalf("set the bath: %v", err)
	}

	lot, err := st.Lot("CQ-0001")
	if err != nil {
		t.Fatalf("read the lot: %v", err)
	}
	if lot.State != model.LotForcing || lot.RoomID != "CQ-F1" || lot.ForceDay != 5 {
		t.Errorf("the lot = %+v", lot)
	}
	if lot.GreenPercent != 60 || lot.HatchPercent != 93 {
		t.Errorf("the lot = %d%% green / %d%% hatched", lot.GreenPercent, lot.HatchPercent)
	}
	if lot.Chill.Days != 55 || lot.Chill.TempDeci != 38 {
		t.Errorf("the cold storage = %+v", lot.Chill)
	}
	if lot.Acid == nil || lot.Acid.Minutes != 6 {
		t.Errorf("the bath = %+v", lot.Acid)
	}

	if err := st.SetAcid("CQ-0001", nil); err != nil {
		t.Fatalf("take the bath off: %v", err)
	}
	lot, err = st.Lot("CQ-0001")
	if err != nil {
		t.Fatalf("read the lot again: %v", err)
	}
	if lot.Acid != nil {
		t.Errorf("the bath record is still there: %+v", lot.Acid)
	}

	if err := st.SetLotRoom("CQ-0001", ""); err != nil {
		t.Fatalf("take the lot off the shelf: %v", err)
	}
	lot, _ = st.Lot("CQ-0001")
	if lot.RoomID != "" {
		t.Errorf("the lot still sits in %s", lot.RoomID)
	}
}

func TestSetterRefusals(t *testing.T) {
	st := store.New()
	if err := st.PutLot(aLot("CQ-0001")); err != nil {
		t.Fatalf("put a lot: %v", err)
	}

	if err := st.SetLotState("CQ-0001", "frozen"); !errors.Is(err, errs.BadRequest) {
		t.Errorf("an unknown state was refused with %v", err)
	}
	if err := st.SetLotState("CQ-9999", model.LotChilled); !errors.Is(err, errs.LotNotFound) {
		t.Errorf("a lot that does not exist was refused with %v", err)
	}
	if err := st.SetLotRoom("CQ-0001", "CQ-R9"); !errors.Is(err, errs.RoomNotFound) {
		t.Errorf("a room that does not exist was refused with %v", err)
	}
	if err := st.SetForceDay("CQ-0001", -1); !errors.Is(err, errs.BadRequest) {
		t.Errorf("a negative day was refused with %v", err)
	}
	if err := st.SetForceDay("CQ-0001", model.ForceDays+1); !errors.Is(err, errs.BadRequest) {
		t.Errorf("a day past the schedule was refused with %v", err)
	}
	if err := st.SetGreen("CQ-0001", 101); !errors.Is(err, errs.BadRequest) {
		t.Errorf("a green share out of range was refused with %v", err)
	}
	if err := st.SetHatch("CQ-0001", -1); !errors.Is(err, errs.BadRequest) {
		t.Errorf("a hatch share out of range was refused with %v", err)
	}
	if err := st.SetChill("CQ-0001", model.Chill{Days: -1}); !errors.Is(err, errs.BadRequest) {
		t.Errorf("negative chilled days were refused with %v", err)
	}
	if err := st.SetAcid("CQ-0001", &model.Acid{Gravity: 1075}); !errors.Is(err, errs.BadRequest) {
		t.Errorf("a bath with no length was refused with %v", err)
	}
	for _, missing := range []string{"CQ-9999"} {
		if err := st.SetGreen(missing, 10); !errors.Is(err, errs.LotNotFound) {
			t.Errorf("SetGreen on a missing lot gave %v", err)
		}
		if err := st.SetHatch(missing, 10); !errors.Is(err, errs.LotNotFound) {
			t.Errorf("SetHatch on a missing lot gave %v", err)
		}
		if err := st.SetChill(missing, model.Chill{Days: 10}); !errors.Is(err, errs.LotNotFound) {
			t.Errorf("SetChill on a missing lot gave %v", err)
		}
		if err := st.SetAcid(missing, nil); !errors.Is(err, errs.LotNotFound) {
			t.Errorf("SetAcid on a missing lot gave %v", err)
		}
		if err := st.SetForceDay(missing, 1); !errors.Is(err, errs.LotNotFound) {
			t.Errorf("SetForceDay on a missing lot gave %v", err)
		}
		if err := st.SetLotRoom(missing, ""); !errors.Is(err, errs.LotNotFound) {
			t.Errorf("SetLotRoom on a missing lot gave %v", err)
		}
	}
}

func TestNextLotID(t *testing.T) {
	st := store.New()
	want := []string{"CQ-0001", "CQ-0002", "CQ-0003"}
	for _, one := range want {
		if got := st.NextLotID(); got != one {
			t.Errorf("the next identifier is %s, want %s", got, one)
		}
	}
	for i := 0; i < 20; i++ {
		st.NextLotID()
	}
	if got := st.NextLotID(); got != "CQ-0024" {
		t.Errorf("the identifier after twenty three is %s", got)
	}
}

func TestPutAndReadARoom(t *testing.T) {
	st := store.New()
	if err := st.PutRoom(aRoom("CQ-F1", model.RoomForce)); err != nil {
		t.Fatalf("put a room: %v", err)
	}
	room, err := st.Room("CQ-F1")
	if err != nil {
		t.Fatalf("read the room: %v", err)
	}
	if room.Trays != 20 || room.SheetsPerTray != 15 {
		t.Errorf("the room = %+v", room)
	}
	if _, err := st.Room("CQ-R9"); !errors.Is(err, errs.RoomNotFound) {
		t.Errorf("a room that does not exist came back with %v", err)
	}
}

func TestPutRoomRefusals(t *testing.T) {
	st := store.New()
	cases := []struct {
		name string
		room model.Room
	}{
		{"no identifier", model.Room{Kind: model.RoomCold, Trays: 1,
			SheetsPerTray: 1, Sensor: model.SensorOK}},
		{"unknown kind", model.Room{ID: "CQ-X1", Kind: "shed", Trays: 1,
			SheetsPerTray: 1, Sensor: model.SensorOK}},
		{"no trays", model.Room{ID: "CQ-X1", Kind: model.RoomCold,
			SheetsPerTray: 1, Sensor: model.SensorOK}},
		{"no sheets per tray", model.Room{ID: "CQ-X1", Kind: model.RoomCold,
			Trays: 1, Sensor: model.SensorOK}},
		{"unknown sensor", model.Room{ID: "CQ-X1", Kind: model.RoomCold,
			Trays: 1, SheetsPerTray: 1, Sensor: "flat"}},
		{"humidity out of range", model.Room{ID: "CQ-X1", Kind: model.RoomCold,
			Trays: 1, SheetsPerTray: 1, Sensor: model.SensorOK, HumidityPercent: 120}},
	}
	for _, tc := range cases {
		if err := st.PutRoom(tc.room); err == nil {
			t.Errorf("%s was accepted", tc.name)
		}
	}
}

func TestListRoomsIsSortedAndFiltered(t *testing.T) {
	st := store.New()
	for _, one := range []struct {
		id   string
		kind model.RoomKind
	}{
		{"CQ-F1", model.RoomForce},
		{"CQ-C1", model.RoomCold},
		{"CQ-C2", model.RoomCold},
	} {
		room := aRoom(one.id, one.kind)
		if one.id == "CQ-C2" {
			room.Sensor = model.SensorGone
		}
		if err := st.PutRoom(room); err != nil {
			t.Fatalf("put %s: %v", one.id, err)
		}
	}

	all := st.ListRooms(store.RoomFilter{})
	for i, want := range []string{"CQ-C1", "CQ-C2", "CQ-F1"} {
		if all[i].ID != want {
			t.Errorf("room %d is %s, want %s", i, all[i].ID, want)
		}
	}
	if got := len(st.ListRooms(store.RoomFilter{Kind: model.RoomCold})); got != 2 {
		t.Errorf("%d cold store(s), want 2", got)
	}
	if got := len(st.ListRooms(store.RoomFilter{Sensor: model.SensorGone})); got != 1 {
		t.Errorf("%d room(s) with a sensor that is gone, want 1", got)
	}
}

func TestRoomSetters(t *testing.T) {
	st := store.New()
	if err := st.PutRoom(aRoom("CQ-F1", model.RoomForce)); err != nil {
		t.Fatalf("put a room: %v", err)
	}
	if err := st.SetRoomClimate("CQ-F1", 252, 82); err != nil {
		t.Fatalf("set the climate: %v", err)
	}
	if err := st.SetSensor("CQ-F1", model.SensorBusy); err != nil {
		t.Fatalf("set the sensor: %v", err)
	}
	room, _ := st.Room("CQ-F1")
	if room.TempDeci != 252 || room.HumidityPercent != 82 || room.Sensor != model.SensorBusy {
		t.Errorf("the room = %+v", room)
	}

	if err := st.SetRoomClimate("CQ-F1", 252, 200); !errors.Is(err, errs.BadRequest) {
		t.Errorf("humidity out of range was refused with %v", err)
	}
	if err := st.SetRoomClimate("CQ-R9", 252, 82); !errors.Is(err, errs.RoomNotFound) {
		t.Errorf("a room that does not exist was refused with %v", err)
	}
	if err := st.SetSensor("CQ-F1", "flat"); !errors.Is(err, errs.BadRequest) {
		t.Errorf("an unknown sensor state was refused with %v", err)
	}
	if err := st.SetSensor("CQ-R9", model.SensorOK); !errors.Is(err, errs.RoomNotFound) {
		t.Errorf("a room that does not exist was refused with %v", err)
	}
}

func TestLotsInARoom(t *testing.T) {
	st := store.New()
	if err := st.PutRoom(aRoom("CQ-C1", model.RoomCold)); err != nil {
		t.Fatalf("put a room: %v", err)
	}
	for _, id := range []string{"CQ-0002", "CQ-0001"} {
		lot := aLot(id)
		lot.State = model.LotChilled
		lot.RoomID = "CQ-C1"
		if err := st.PutLot(lot); err != nil {
			t.Fatalf("put %s: %v", id, err)
		}
	}
	if err := st.PutLot(aLot("CQ-0003")); err != nil {
		t.Fatalf("put CQ-0003: %v", err)
	}

	in := st.LotsIn("CQ-C1")
	if len(in) != 2 {
		t.Fatalf("%d lot(s) in the room, want 2", len(in))
	}
	if in[0].ID != "CQ-0001" || in[1].ID != "CQ-0002" {
		t.Errorf("the room holds %s and %s", in[0].ID, in[1].ID)
	}
	if got := len(st.LotsIn("CQ-C2")); got != 0 {
		t.Errorf("%d lot(s) in a room that does not exist", got)
	}
}

func TestReadings(t *testing.T) {
	st := store.New()
	for i := 1; i <= 3; i++ {
		st.AppendReading(model.Reading{RoomID: "CQ-F1", Minute: i, TempDeci: 228})
	}
	st.AppendReading(model.Reading{RoomID: "CQ-C1", Minute: 4, TempDeci: 32})

	if got := len(st.Readings("")); got != 4 {
		t.Errorf("%d reading(s) in all, want 4", got)
	}
	one := st.Readings("CQ-F1")
	if len(one) != 3 {
		t.Fatalf("%d reading(s) of CQ-F1, want 3", len(one))
	}
	for i, reading := range one {
		if reading.Minute != i+1 {
			t.Errorf("reading %d was taken at minute %d", i, reading.Minute)
		}
	}
	if got := len(st.Readings("CQ-R9")); got != 0 {
		t.Errorf("%d reading(s) of a room that does not exist", got)
	}
}

func TestVarieties(t *testing.T) {
	st := store.New()
	for _, one := range []struct{ id, variety string }{
		{"CQ-0001", "秋丰×白玉"},
		{"CQ-0002", "春蕾×镇珠"},
		{"CQ-0003", "秋丰×白玉"},
		{"CQ-0004", ""},
	} {
		lot := aLot(one.id)
		lot.Variety = one.variety
		if err := st.PutLot(lot); err != nil {
			t.Fatalf("put %s: %v", one.id, err)
		}
	}
	got := st.Varieties()
	if len(got) != 2 {
		t.Fatalf("%d variety(ies), want 2: %v", len(got), got)
	}
	if got[0] != "春蕾×镇珠" || got[1] != "秋丰×白玉" {
		t.Errorf("the varieties are %v", got)
	}
}

func TestConcurrentReadsAndWrites(t *testing.T) {
	st := store.New()
	if err := st.PutRoom(aRoom("CQ-F1", model.RoomForce)); err != nil {
		t.Fatalf("put a room: %v", err)
	}
	if err := st.PutLot(aLot("CQ-0001")); err != nil {
		t.Fatalf("put a lot: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if n%2 == 0 {
				if err := st.SetGreen("CQ-0001", n*5); err != nil {
					t.Errorf("set the green share: %v", err)
				}
				st.AppendReading(model.Reading{RoomID: "CQ-F1", Minute: n})
				return
			}
			if _, err := st.Lot("CQ-0001"); err != nil {
				t.Errorf("read the lot: %v", err)
			}
			st.ListLots(store.LotFilter{})
			st.ListRooms(store.RoomFilter{})
			st.Readings("")
		}(i)
	}
	wg.Wait()

	if got := len(st.Readings("CQ-F1")); got != 8 {
		t.Errorf("%d reading(s) were booked, want 8", got)
	}
}
