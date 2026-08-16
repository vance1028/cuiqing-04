// Package seed loads the demo data set of the egg station.
//
// The set is small enough to read in one sitting and wide enough that every path of
// the workshop is covered: lots that were given an acid bath and lots that were not,
// cold storage that is short, long, too warm and just right, rooms whose sensor
// answers straight away, answers late or does not answer at all, and one forcing room
// that holds nothing.
package seed

import (
	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/store"
)

// The identifiers a caller can reach for by name.
const (
	// ColdRoomID is the cold store whose sensor answers on a second attempt and
	// whose reading is inside its band.
	ColdRoomID = "CQ-C1"
	// WarmColdRoomID is the cold store whose sensor answers on a second attempt and
	// whose reading is outside its band.
	WarmColdRoomID = "CQ-C2"
	// ForceRoomID is the forcing room that is on target.
	ForceRoomID = "CQ-F1"
	// DampRoomID is the forcing room whose humidity is outside its band.
	DampRoomID = "CQ-F2"
	// BlindRoomID is the forcing room whose sensor does not answer.
	BlindRoomID = "CQ-F3"
	// EmptyRoomID is the forcing room that holds nothing.
	EmptyRoomID = "CQ-F4"
)

// The lots a caller can reach for by name.
const (
	// PlainLotID is a lot that was never given an acid bath.
	PlainLotID = "CQ-0001"
	// ShortChillLotID is a lot that has had too few chilled days.
	ShortChillLotID = "CQ-0002"
	// BathedLotID is a lot that was given an acid bath.
	BathedLotID = "CQ-0004"
	// GreenedLotID is a lot whose eggs have turned blue green.
	GreenedLotID = "CQ-0005"
	// HatchedLotID is a lot that hatched well.
	HatchedLotID = "CQ-0006"
	// LongChillLotID is a lot that has had too many chilled days.
	LongChillLotID = "CQ-0007"
	// ScrappedLotID is a lot that was thrown out.
	ScrappedLotID = "CQ-0008"
	// StoredLotID is a lot that is on the books but not yet chilled.
	StoredLotID = "CQ-0010"
)

// The varieties the demo lots came from.
const (
	VarietyChunlei = "春蕾×镇珠"
	VarietyJingsu  = "菁松×皓月"
	VarietyQiufeng = "秋丰×白玉"
)

// Keeper is the name the demo writes its changes under.
const Keeper = "催青室甲"

// rooms returns the rooms of the demo station.
func rooms() []model.Room {
	return []model.Room{
		{ID: ColdRoomID, Name: "一号冷库", Kind: model.RoomCold,
			Trays: 40, SheetsPerTray: 20,
			TempDeci: 32, HumidityPercent: 60, Sensor: model.SensorBusy},

		{ID: WarmColdRoomID, Name: "二号冷库", Kind: model.RoomCold,
			Trays: 30, SheetsPerTray: 20,
			TempDeci: 68, HumidityPercent: 62, Sensor: model.SensorBusy},

		{ID: ForceRoomID, Name: "一号催青室", Kind: model.RoomForce,
			Trays: 24, SheetsPerTray: 15,
			TempDeci: 228, HumidityPercent: 80, Sensor: model.SensorOK},

		{ID: DampRoomID, Name: "二号催青室", Kind: model.RoomForce,
			Trays: 18, SheetsPerTray: 15,
			TempDeci: 252, HumidityPercent: 88, Sensor: model.SensorOK},

		{ID: BlindRoomID, Name: "三号催青室", Kind: model.RoomForce,
			Trays: 12, SheetsPerTray: 15,
			TempDeci: 255, HumidityPercent: 82, Sensor: model.SensorGone},

		{ID: EmptyRoomID, Name: "四号催青室", Kind: model.RoomForce,
			Trays: 12, SheetsPerTray: 15,
			TempDeci: 250, HumidityPercent: 80, Sensor: model.SensorOK},
	}
}

// lots returns the lots of the demo station.
func lots() []model.Lot {
	return []model.Lot{
		{ID: PlainLotID, Name: "一号批", Variety: VarietyChunlei, Sheets: 40,
			Origin: "东林蚕种场", State: model.LotChilled,
			Chill: model.Chill{Days: 45, TempDeci: 32}, RoomID: ColdRoomID},

		{ID: ShortChillLotID, Name: "二号批", Variety: VarietyJingsu, Sheets: 30,
			Origin: "州河蚕种场", State: model.LotChilled,
			Chill: model.Chill{Days: 20, TempDeci: 30}, RoomID: ColdRoomID,
			Acid: &model.Acid{Minutes: 5, Gravity: 1075, TempDeci: 460}},

		{ID: "CQ-0003", Name: "三号批", Variety: VarietyChunlei, Sheets: 18,
			Origin: "东林蚕种场", State: model.LotForcing,
			Chill: model.Chill{Days: 60, TempDeci: 35}, RoomID: ForceRoomID,
			ForceDay: 4},

		{ID: BathedLotID, Name: "四号批", Variety: VarietyQiufeng, Sheets: 12,
			Origin: "明溪蚕种场", State: model.LotForcing,
			Chill: model.Chill{Days: 50, TempDeci: 40}, RoomID: ForceRoomID,
			ForceDay: 7,
			Acid:     &model.Acid{Minutes: 6, Gravity: 1092, TempDeci: 478}},

		{ID: GreenedLotID, Name: "五号批", Variety: VarietyJingsu, Sheets: 25,
			Origin: "州河蚕种场", State: model.LotGreened,
			Chill: model.Chill{Days: 75, TempDeci: 45}, RoomID: DampRoomID,
			ForceDay: 10, GreenPercent: 88},

		{ID: HatchedLotID, Name: "六号批", Variety: VarietyQiufeng, Sheets: 15,
			Origin: "明溪蚕种场", State: model.LotHatched,
			Chill:    model.Chill{Days: 55, TempDeci: 38},
			ForceDay: model.ForceDays, GreenPercent: 97, HatchPercent: 96,
			Acid: &model.Acid{Minutes: 5, Gravity: 1083, TempDeci: 465}},

		{ID: LongChillLotID, Name: "七号批", Variety: VarietyChunlei, Sheets: 20,
			Origin: "东林蚕种场", State: model.LotHatched,
			Chill:    model.Chill{Days: 130, TempDeci: 30},
			ForceDay: model.ForceDays, GreenPercent: 92, HatchPercent: 91},

		{ID: ScrappedLotID, Name: "八号批", Variety: VarietyJingsu, Sheets: 10,
			Origin: "州河蚕种场", State: model.LotScrapped,
			Chill: model.Chill{Days: 40, TempDeci: 72}, RoomID: WarmColdRoomID},

		{ID: "CQ-0009", Name: "九号批", Variety: VarietyQiufeng, Sheets: 16,
			Origin: "明溪蚕种场", State: model.LotForcing,
			Chill: model.Chill{Days: 48, TempDeci: 42}, RoomID: BlindRoomID,
			ForceDay: 9,
			Acid:     &model.Acid{Minutes: 7, Gravity: 1100, TempDeci: 480}},

		{ID: StoredLotID, Name: "十号批", Variety: VarietyQiufeng, Sheets: 22,
			Origin: "明溪蚕种场", State: model.LotStored,
			Chill: model.Chill{Days: 0, TempDeci: 0}},
	}
}

// Load writes the demo data set into a store.
func Load(st *store.Store) error {
	if st == nil {
		return errs.New(errs.CodeBadRequest, "seed: no store")
	}
	for _, room := range rooms() {
		if err := st.PutRoom(room); err != nil {
			return errs.Wrap(errs.CodeBadRequest, err, "seed room %s", room.ID)
		}
	}
	written := 0
	for _, lot := range lots() {
		if err := st.PutLot(lot); err != nil {
			return errs.Wrap(errs.CodeBadRequest, err, "seed lot %s", lot.ID)
		}
		written++
	}
	// The identifiers of the demo lots are handed out in order, so the next lot the
	// workshop opens carries on from the last of them.
	for i := 0; i < written; i++ {
		st.NextLotID()
	}
	return nil
}

// Lots returns the demo lots so a test can read the numbers off them.
func Lots() []model.Lot {
	return lots()
}

// Rooms returns the demo rooms so a test can read the numbers off them.
func Rooms() []model.Room {
	return rooms()
}
