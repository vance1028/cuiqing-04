// Package store keeps the record of the egg station in memory.
//
// Everything the station knows lives here behind one mutex. Readers get copies, so
// a caller can never reach in and change what the store holds.
package store

import (
	"sort"
	"sync"

	"cuiqing/internal/errs"
	"cuiqing/internal/model"
)

// Store is the in-memory record of the station.
type Store struct {
	mu sync.RWMutex

	lots     map[string]model.Lot
	rooms    map[string]model.Room
	readings []model.Reading

	// nextLot is the number the next lot identifier is built from.
	nextLot int
}

// New builds an empty store.
func New() *Store {
	return &Store{
		lots:     map[string]model.Lot{},
		rooms:    map[string]model.Room{},
		readings: make([]model.Reading, 0, 256),
	}
}

// PutLot writes one lot of eggs.
func (s *Store) PutLot(lot model.Lot) error {
	if lot.ID == "" {
		return errs.New(errs.CodeBadRequest, "lot: no identifier")
	}
	if lot.Sheets <= 0 {
		return errs.New(errs.CodeBadRequest, "lot %s: sheets must be positive", lot.ID)
	}
	if !model.KnownLotState(lot.State) {
		return errs.New(errs.CodeBadRequest, "lot %s: unknown state %q", lot.ID, lot.State)
	}
	if lot.Chill.Days < 0 {
		return errs.New(errs.CodeBadRequest, "lot %s: chilled days cannot be negative", lot.ID)
	}
	if lot.ForceDay < 0 || lot.ForceDay > model.ForceDays {
		return errs.New(errs.CodeBadRequest, "lot %s: forcing day out of range", lot.ID)
	}
	if lot.GreenPercent < 0 || lot.GreenPercent > 100 {
		return errs.New(errs.CodeBadRequest, "lot %s: green share out of range", lot.ID)
	}
	if lot.HatchPercent < 0 || lot.HatchPercent > 100 {
		return errs.New(errs.CodeBadRequest, "lot %s: hatch share out of range", lot.ID)
	}
	if lot.Acid != nil && lot.Acid.Minutes <= 0 {
		return errs.New(errs.CodeBadRequest, "lot %s: an acid bath needs a length", lot.ID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lots[lot.ID] = lot.Clone()
	return nil
}

// Lot returns one lot of eggs.
func (s *Store) Lot(id string) (model.Lot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	lot, ok := s.lots[id]
	if !ok {
		return model.Lot{}, errs.New(errs.CodeLotNotFound, "lot %s is not on the books", id)
	}
	return lot.Clone(), nil
}

// LotFilter narrows a listing of lots.
type LotFilter struct {
	State   model.LotState
	RoomID  string
	Variety string
	Acided  string
}

// ListLots returns the lots that match a filter, sorted by identifier.
func (s *Store) ListLots(filter LotFilter) []model.Lot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Lot, 0, len(s.lots))
	for _, lot := range s.lots {
		if filter.State != "" && lot.State != filter.State {
			continue
		}
		if filter.RoomID != "" && lot.RoomID != filter.RoomID {
			continue
		}
		if filter.Variety != "" && lot.Variety != filter.Variety {
			continue
		}
		switch filter.Acided {
		case "yes":
			if !lot.Acided() {
				continue
			}
		case "no":
			if lot.Acided() {
				continue
			}
		}
		out = append(out, lot.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SetLotState writes where a lot stands.
func (s *Store) SetLotState(id string, state model.LotState) error {
	if !model.KnownLotState(state) {
		return errs.New(errs.CodeBadRequest, "unknown state %q", state)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lot, ok := s.lots[id]
	if !ok {
		return errs.New(errs.CodeLotNotFound, "lot %s is not on the books", id)
	}
	lot.State = state
	s.lots[id] = lot
	return nil
}

// SetLotRoom writes which room a lot sits in; an empty room takes it off the shelf.
func (s *Store) SetLotRoom(id, roomID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	lot, ok := s.lots[id]
	if !ok {
		return errs.New(errs.CodeLotNotFound, "lot %s is not on the books", id)
	}
	if roomID != "" {
		if _, ok := s.rooms[roomID]; !ok {
			return errs.New(errs.CodeRoomNotFound, "room %s is not on the plan", roomID)
		}
	}
	lot.RoomID = roomID
	s.lots[id] = lot
	return nil
}

// SetForceDay writes which day of the forcing schedule a lot is on.
func (s *Store) SetForceDay(id string, day int) error {
	if day < 0 || day > model.ForceDays {
		return errs.New(errs.CodeBadRequest, "forcing day %d is not on the schedule", day)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lot, ok := s.lots[id]
	if !ok {
		return errs.New(errs.CodeLotNotFound, "lot %s is not on the books", id)
	}
	lot.ForceDay = day
	s.lots[id] = lot
	return nil
}

// SetGreen writes how much of a lot has turned blue green.
func (s *Store) SetGreen(id string, percent int) error {
	if percent < 0 || percent > 100 {
		return errs.New(errs.CodeBadRequest, "green share out of range")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lot, ok := s.lots[id]
	if !ok {
		return errs.New(errs.CodeLotNotFound, "lot %s is not on the books", id)
	}
	lot.GreenPercent = percent
	s.lots[id] = lot
	return nil
}

// SetHatch writes how much of a lot hatched.
func (s *Store) SetHatch(id string, percent int) error {
	if percent < 0 || percent > 100 {
		return errs.New(errs.CodeBadRequest, "hatch share out of range")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lot, ok := s.lots[id]
	if !ok {
		return errs.New(errs.CodeLotNotFound, "lot %s is not on the books", id)
	}
	lot.HatchPercent = percent
	s.lots[id] = lot
	return nil
}

// SetChill writes the cold storage a lot has had.
func (s *Store) SetChill(id string, chill model.Chill) error {
	if chill.Days < 0 {
		return errs.New(errs.CodeBadRequest, "chilled days cannot be negative")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lot, ok := s.lots[id]
	if !ok {
		return errs.New(errs.CodeLotNotFound, "lot %s is not on the books", id)
	}
	lot.Chill = chill
	s.lots[id] = lot
	return nil
}

// SetAcid writes the acid bath a lot was given; a nil bath takes the record off.
func (s *Store) SetAcid(id string, acid *model.Acid) error {
	if acid != nil && acid.Minutes <= 0 {
		return errs.New(errs.CodeBadRequest, "an acid bath needs a length")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lot, ok := s.lots[id]
	if !ok {
		return errs.New(errs.CodeLotNotFound, "lot %s is not on the books", id)
	}
	if acid == nil {
		lot.Acid = nil
	} else {
		bath := *acid
		lot.Acid = &bath
	}
	s.lots[id] = lot
	return nil
}

// NextLotID hands out the next lot identifier.
func (s *Store) NextLotID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextLot++
	return lotID(s.nextLot)
}

// lotID renders a lot identifier.
func lotID(n int) string {
	const digits = "0123456789"
	out := []byte("CQ-0000")
	for i := len(out) - 1; i >= 3 && n > 0; i-- {
		out[i] = digits[n%10]
		n /= 10
	}
	return string(out)
}

// PutRoom writes one room.
func (s *Store) PutRoom(room model.Room) error {
	if room.ID == "" {
		return errs.New(errs.CodeBadRequest, "room: no identifier")
	}
	if !model.KnownRoomKind(room.Kind) {
		return errs.New(errs.CodeBadRequest, "room %s: unknown kind %q", room.ID, room.Kind)
	}
	if room.Trays <= 0 || room.SheetsPerTray <= 0 {
		return errs.New(errs.CodeBadRequest, "room %s: capacity must be positive", room.ID)
	}
	if !model.KnownSensorState(room.Sensor) {
		return errs.New(errs.CodeBadRequest, "room %s: unknown sensor state %q", room.ID, room.Sensor)
	}
	if room.HumidityPercent < 0 || room.HumidityPercent > 100 {
		return errs.New(errs.CodeBadRequest, "room %s: humidity out of range", room.ID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rooms[room.ID] = room
	return nil
}

// Room returns one room.
func (s *Store) Room(id string) (model.Room, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	room, ok := s.rooms[id]
	if !ok {
		return model.Room{}, errs.New(errs.CodeRoomNotFound, "room %s is not on the plan", id)
	}
	return room, nil
}

// RoomFilter narrows a listing of rooms.
type RoomFilter struct {
	Kind   model.RoomKind
	Sensor model.SensorState
}

// ListRooms returns the rooms that match a filter, sorted by identifier.
func (s *Store) ListRooms(filter RoomFilter) []model.Room {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Room, 0, len(s.rooms))
	for _, room := range s.rooms {
		if filter.Kind != "" && room.Kind != filter.Kind {
			continue
		}
		if filter.Sensor != "" && room.Sensor != filter.Sensor {
			continue
		}
		out = append(out, room)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SetRoomClimate writes what a room's sensor read.
func (s *Store) SetRoomClimate(id string, tempDeci, humidityPercent int) error {
	if humidityPercent < 0 || humidityPercent > 100 {
		return errs.New(errs.CodeBadRequest, "humidity out of range")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	room, ok := s.rooms[id]
	if !ok {
		return errs.New(errs.CodeRoomNotFound, "room %s is not on the plan", id)
	}
	room.TempDeci = tempDeci
	room.HumidityPercent = humidityPercent
	s.rooms[id] = room
	return nil
}

// SetSensor writes whether a room's sensor answers.
func (s *Store) SetSensor(id string, state model.SensorState) error {
	if !model.KnownSensorState(state) {
		return errs.New(errs.CodeBadRequest, "unknown sensor state %q", state)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	room, ok := s.rooms[id]
	if !ok {
		return errs.New(errs.CodeRoomNotFound, "room %s is not on the plan", id)
	}
	room.Sensor = state
	s.rooms[id] = room
	return nil
}

// LotsIn returns the lots that sit in one room, sorted by identifier.
func (s *Store) LotsIn(roomID string) []model.Lot {
	return s.ListLots(LotFilter{RoomID: roomID})
}

// AppendReading books one reading of a room's sensor.
func (s *Store) AppendReading(reading model.Reading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readings = append(s.readings, reading)
}

// Readings returns the readings of one room in the order they were taken, or every
// reading when roomID is empty.
func (s *Store) Readings(roomID string) []model.Reading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Reading, 0, len(s.readings))
	for _, reading := range s.readings {
		if roomID != "" && reading.RoomID != roomID {
			continue
		}
		out = append(out, reading)
	}
	return out
}

// Varieties returns every variety on the books, sorted by name.
func (s *Store) Varieties() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seen := map[string]bool{}
	out := make([]string, 0, 8)
	for _, lot := range s.lots {
		if lot.Variety == "" || seen[lot.Variety] {
			continue
		}
		seen[lot.Variety] = true
		out = append(out, lot.Variety)
	}
	sort.Strings(out)
	return out
}
