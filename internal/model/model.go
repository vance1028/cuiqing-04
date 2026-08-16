// Package model holds the things the egg station keeps track of.
//
// Silkworm eggs arrive as lots, are held in cold storage, some are given an acid
// bath, and are then forced: ten or so days in a warm room on a rising temperature
// schedule until the eggs turn blue green and hatch. The types below are plain data
// with small helpers; nothing here reaches out to a store or to the clock.
package model

// EggsPerSheet is how many eggs one sheet holds.
const EggsPerSheet = 25000

// The band cold storage has to stay inside, in tenths of a degree.
const (
	ChillTempFloorDeci   = 20
	ChillTempCeilingDeci = 55
)

// The number of days a lot may spend in cold storage.
const (
	ChillMinDays = 30
	ChillMaxDays = 120
)

// The band a forcing room has to stay inside, in tenths of a degree.
const (
	ForceTempFloorDeci   = 220
	ForceTempCeilingDeci = 262
)

// The band the humidity of a forcing room has to stay inside, in whole percent.
const (
	HumidityFloor   = 75
	HumidityCeiling = 85
)

// HoursPerDay is how many hours one day of the forcing schedule has.
const HoursPerDay = 24

// LightHours is how many of those hours the lamps are on.
const LightHours = 18

// Shelves is how many shelves a forcing room has; trays move up one every day.
const Shelves = 3

// ForceDays is how many days the forcing schedule runs.
const ForceDays = 11

// The hatch rates that separate a good batch from a poor one, in whole percent.
const (
	HatchGood = 95
	HatchFair = 90
)

// LotState says where a lot of eggs stands.
type LotState string

// The states a lot moves through.
const (
	// LotStored means the lot is on the books but not yet in cold storage.
	LotStored LotState = "stored"
	// LotChilled means the lot is in cold storage.
	LotChilled LotState = "chilled"
	// LotForcing means the lot is in a forcing room.
	LotForcing LotState = "forcing"
	// LotGreened means the eggs of the lot have turned blue green.
	LotGreened LotState = "greened"
	// LotHatched means the lot has hatched.
	LotHatched LotState = "hatched"
	// LotScrapped means the lot was thrown out.
	LotScrapped LotState = "scrapped"
)

// LotStates returns every state a lot can be in, in the order it moves through
// them.
func LotStates() []LotState {
	return []LotState{
		LotStored, LotChilled, LotForcing, LotGreened, LotHatched, LotScrapped,
	}
}

// KnownLotState reports whether value names a state a lot can be in.
func KnownLotState(value LotState) bool {
	for _, state := range LotStates() {
		if state == value {
			return true
		}
	}
	return false
}

// LotStateLabel is the label the log prints for a state.
func LotStateLabel(state LotState) string {
	switch state {
	case LotStored:
		return "入库"
	case LotChilled:
		return "冷藏"
	case LotForcing:
		return "催青"
	case LotGreened:
		return "转青"
	case LotHatched:
		return "孵化"
	case LotScrapped:
		return "淘汰"
	default:
		return string(state)
	}
}

// Chill is the cold storage a lot has had.
type Chill struct {
	// Days is how many days the lot spent in cold storage.
	Days int `json:"days"`
	// TempDeci is the cold room temperature, in tenths of a degree.
	TempDeci int `json:"temp_deci"`
}

// Acid is the acid bath a lot was given.
//
// Only some lots are given one, so a lot carries this as an optional pointer.
type Acid struct {
	// Minutes is how long the lot was in the bath.
	Minutes int `json:"minutes"`
	// Gravity is the specific gravity of the bath, in thousandths.
	Gravity int `json:"gravity"`
	// TempDeci is the bath temperature, in tenths of a degree.
	TempDeci int `json:"temp_deci"`
}

// Lot is one lot of silkworm eggs.
type Lot struct {
	ID string `json:"id"`
	// Name is what the workshop calls the lot.
	Name string `json:"name"`
	// Variety is the cross the eggs came from.
	Variety string `json:"variety"`
	// Sheets is how many sheets of eggs the lot holds.
	Sheets int `json:"sheets"`
	// Origin is the farm the lot came from.
	Origin string `json:"origin"`
	// State says where the lot stands.
	State LotState `json:"state"`
	// Chill is the cold storage the lot has had.
	Chill Chill `json:"chill"`
	// Acid is the acid bath the lot was given, nil when it was not given one.
	Acid *Acid `json:"acid,omitempty"`
	// RoomID is the room the lot sits in, empty when it is in none.
	RoomID string `json:"room_id,omitempty"`
	// ForceDay is which day of the forcing schedule the lot is on, zero before it
	// starts.
	ForceDay int `json:"force_day"`
	// GreenPercent is how much of the lot has turned blue green.
	GreenPercent int `json:"green_percent"`
	// HatchPercent is how much of the lot hatched.
	HatchPercent int `json:"hatch_percent"`
}

// Eggs returns how many eggs the lot holds.
func (l Lot) Eggs() int {
	return l.Sheets * EggsPerSheet
}

// Acided reports whether the lot was given an acid bath.
func (l Lot) Acided() bool {
	return l.Acid != nil
}

// Alive reports whether the lot is still worth working on.
func (l Lot) Alive() bool {
	return l.State != LotScrapped
}

// OnTheShelf reports whether the lot sits in a room right now.
func (l Lot) OnTheShelf() bool {
	return l.RoomID != "" && (l.State == LotChilled || l.State == LotForcing)
}

// Forcing reports whether the lot is being forced right now.
func (l Lot) Forcing() bool {
	return l.State == LotForcing
}

// Done reports whether the lot has finished its run.
func (l Lot) Done() bool {
	return l.State == LotHatched || l.State == LotScrapped
}

// ChillShort reports whether the lot has had less cold storage than it needs.
func (l Lot) ChillShort() bool {
	return l.Chill.Days < ChillMinDays
}

// ChillLong reports whether the lot has had more cold storage than it may take.
func (l Lot) ChillLong() bool {
	return l.Chill.Days > ChillMaxDays
}

// ChillWarm reports whether the lot was held outside the cold storage band.
func (l Lot) ChillWarm() bool {
	if l.Chill.Days == 0 {
		return false
	}
	return l.Chill.TempDeci < ChillTempFloorDeci || l.Chill.TempDeci > ChillTempCeilingDeci
}

// ChillOK reports whether the cold storage of the lot is within every limit.
func (l Lot) ChillOK() bool {
	return !l.ChillShort() && !l.ChillLong() && !l.ChillWarm()
}

// DaysLeft returns how many days of forcing the lot still has.
func (l Lot) DaysLeft() int {
	if l.ForceDay >= ForceDays {
		return 0
	}
	return ForceDays - l.ForceDay
}

// Progress returns how far through the forcing schedule the lot is, in whole
// percent.
func (l Lot) Progress() int {
	if l.ForceDay <= 0 {
		return 0
	}
	if l.ForceDay >= ForceDays {
		return 100
	}
	return l.ForceDay * 100 / ForceDays
}

// HatchBand grades the hatch rate of the lot.
func (l Lot) HatchBand() string {
	switch {
	case l.HatchPercent >= HatchGood:
		return "good"
	case l.HatchPercent >= HatchFair:
		return "fair"
	case l.HatchPercent > 0:
		return "poor"
	default:
		return "none"
	}
}

// Clone returns a copy of the lot that shares nothing with it.
func (l Lot) Clone() Lot {
	out := l
	if l.Acid != nil {
		acid := *l.Acid
		out.Acid = &acid
	}
	return out
}

// SensorState says whether a room's sensor answers.
type SensorState string

// The states a sensor can be in.
const (
	// SensorOK means the sensor answers straight away.
	SensorOK SensorState = "ok"
	// SensorBusy means the sensor answers on a second attempt.
	SensorBusy SensorState = "busy"
	// SensorGone means the sensor does not answer at all.
	SensorGone SensorState = "gone"
)

// SensorStates returns every state a sensor can be in.
func SensorStates() []SensorState {
	return []SensorState{SensorOK, SensorBusy, SensorGone}
}

// KnownSensorState reports whether value names a state a sensor can be in.
func KnownSensorState(value SensorState) bool {
	for _, state := range SensorStates() {
		if state == value {
			return true
		}
	}
	return false
}

// RoomKind says what a room is used for.
type RoomKind string

// The kinds of room the station has.
const (
	// RoomCold is a cold store.
	RoomCold RoomKind = "cold"
	// RoomForce is a forcing room.
	RoomForce RoomKind = "force"
)

// RoomKinds returns every kind of room the station has.
func RoomKinds() []RoomKind {
	return []RoomKind{RoomCold, RoomForce}
}

// KnownRoomKind reports whether value names a kind of room the station has.
func KnownRoomKind(value RoomKind) bool {
	for _, kind := range RoomKinds() {
		if kind == value {
			return true
		}
	}
	return false
}

// RoomKindLabel is the label the log prints for a kind of room.
func RoomKindLabel(kind RoomKind) string {
	switch kind {
	case RoomCold:
		return "冷库"
	case RoomForce:
		return "催青室"
	default:
		return string(kind)
	}
}

// Room is one room of the station.
type Room struct {
	ID string `json:"id"`
	// Name is what the workshop calls the room.
	Name string `json:"name"`
	// Kind says what the room is used for.
	Kind RoomKind `json:"kind"`
	// Trays is how many trays the room holds.
	Trays int `json:"trays"`
	// SheetsPerTray is how many sheets fit in one tray.
	SheetsPerTray int `json:"sheets_per_tray"`
	// TempDeci is the room temperature, in tenths of a degree.
	TempDeci int `json:"temp_deci"`
	// HumidityPercent is the humidity of the room, in whole percent.
	HumidityPercent int `json:"humidity_percent"`
	// Sensor says whether the room's sensor answers.
	Sensor SensorState `json:"sensor"`
}

// Sheets returns how many sheets the room holds when every tray is full.
func (r Room) Sheets() int {
	return r.Trays * r.SheetsPerTray
}

// TempLabel renders the room temperature the way the log prints it.
func (r Room) TempLabel() string {
	return DeciLabel(r.TempDeci)
}

// TempOK reports whether the room sits inside the band its kind has to stay in.
func (r Room) TempOK() bool {
	switch r.Kind {
	case RoomCold:
		return r.TempDeci >= ChillTempFloorDeci && r.TempDeci <= ChillTempCeilingDeci
	case RoomForce:
		return r.TempDeci >= ForceTempFloorDeci && r.TempDeci <= ForceTempCeilingDeci
	default:
		return false
	}
}

// HumidityOK reports whether the humidity of the room is inside its band.
//
// A cold store is not held to a humidity band.
func (r Room) HumidityOK() bool {
	if r.Kind != RoomForce {
		return true
	}
	return r.HumidityPercent >= HumidityFloor && r.HumidityPercent <= HumidityCeiling
}

// Answers reports whether the room's sensor answers at all.
func (r Room) Answers() bool {
	return r.Sensor != SensorGone
}

// Light says whether the lamps of a forcing room are on.
type Light string

// The two halves of the lighting day.
const (
	// LightOn means the lamps are on.
	LightOn Light = "light"
	// LightOff means the lamps are off.
	LightOff Light = "dark"
)

// LightLabel is the label the log prints for a half of the lighting day.
func LightLabel(light Light) string {
	switch light {
	case LightOn:
		return "明"
	case LightOff:
		return "暗"
	default:
		return string(light)
	}
}

// Stage names one stage of the forcing schedule.
type Stage string

// The stages of the forcing schedule.
const (
	// StagePrep is the two days of lighting before the schedule proper starts.
	StagePrep Stage = "prep"
	// StageEarly is the first half of the schedule, held at the lower temperature.
	StageEarly Stage = "early"
	// StageLate is the second half, held at the higher temperature.
	StageLate Stage = "late"
	// StageGreen is the last stretch, when the eggs turn blue green.
	StageGreen Stage = "green"
)

// Stages returns every stage of the forcing schedule, in order.
func Stages() []Stage {
	return []Stage{StagePrep, StageEarly, StageLate, StageGreen}
}

// StageLabel is the label the log prints for a stage.
func StageLabel(stage Stage) string {
	switch stage {
	case StagePrep:
		return "预备"
	case StageEarly:
		return "前期"
	case StageLate:
		return "后期"
	case StageGreen:
		return "转青"
	default:
		return string(stage)
	}
}

// Reading is one reading of a room's sensor.
type Reading struct {
	RoomID string `json:"room_id"`
	// Minute is when the reading was taken, counted from the start of the round.
	Minute int `json:"minute"`
	// TempDeci is the temperature that was read, in tenths of a degree.
	TempDeci int `json:"temp_deci"`
	// HumidityPercent is the humidity that was read, in whole percent.
	HumidityPercent int `json:"humidity_percent"`
	// Attempts is how many times the sensor had to be read.
	Attempts int `json:"attempts"`
}

// TempLabel renders the temperature of the reading.
func (r Reading) TempLabel() string {
	return DeciLabel(r.TempDeci)
}

// DeciLabel renders a temperature held in tenths of a degree.
func DeciLabel(deci int) string {
	sign := ""
	if deci < 0 {
		sign = "-"
		deci = -deci
	}
	return sign + itoa(deci/10) + "." + itoa(deci%10) + "℃"
}

// itoa renders a non negative whole number.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := [20]byte{}
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}
