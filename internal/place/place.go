// Package place lays the lots of a room out into trays.
//
// A tray holds a fixed number of sheets, so a lot with more sheets than that is cut
// in half and each half is looked at again; a half that is still too big is cut
// again. The work is therefore a list that grows while it is being walked, and the
// walk has to reach the pieces that were put on the end of it: a range over the list
// fixes its length before the first cut, so everything added after that is never
// looked at and the pieces simply go missing.
package place

import (
	"sort"

	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/store"
)

// Service lays the lots out.
type Service struct {
	store *store.Store
}

// New builds a place service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Tray is one tray of the layout.
type Tray struct {
	// Index is the position of the tray in the room, counted from one.
	Index int `json:"index"`
	// LotID is the lot the tray holds.
	LotID string `json:"lot_id"`
	// Sheets is how many sheets are in the tray.
	Sheets int `json:"sheets"`
	// Shelf is which shelf the tray sits on.
	Shelf int `json:"shelf"`
}

// Layout is how the lots of one room are laid out.
type Layout struct {
	RoomID string `json:"room_id"`
	// Name is what the workshop calls the room.
	Name string `json:"name"`
	// SheetsPerTray is how many sheets fit in one tray.
	SheetsPerTray int `json:"sheets_per_tray"`
	// TraysAvailable is how many trays the room has.
	TraysAvailable int `json:"trays_available"`
	// Trays lists the trays the lots were cut into.
	Trays []Tray `json:"trays"`
	// Lots is how many lots were laid out.
	Lots int `json:"lots"`
	// Sheets is how many sheets the lots hold between them.
	Sheets int `json:"sheets"`
	// Covered is how many sheets the trays hold between them.
	Covered int `json:"covered"`
	// Over reports whether the layout needs more trays than the room has.
	Over bool `json:"over"`
}

// Complete reports whether the trays cover every sheet of every lot.
func (l Layout) Complete() bool {
	return l.Covered == l.Sheets
}

// Missing returns how many sheets the trays do not cover.
func (l Layout) Missing() int {
	if l.Covered >= l.Sheets {
		return 0
	}
	return l.Sheets - l.Covered
}

// piece is one lump of sheets waiting to be cut down to a tray.
type piece struct {
	lotID  string
	sheets int
}

// Of lays the lots of one room out into trays.
//
// Every lot of the room goes on the work list whole. A piece that does not fit in
// one tray is cut in half and both halves go on the end of the list, so they are
// looked at in their turn; the walk therefore has to keep going while the list is
// still growing.
func (s *Service) Of(roomID string) (Layout, error) {
	room, err := s.store.Room(roomID)
	if err != nil {
		return Layout{}, err
	}
	lots := s.store.LotsIn(room.ID)

	layout := Layout{
		RoomID:         room.ID,
		Name:           room.Name,
		SheetsPerTray:  room.SheetsPerTray,
		TraysAvailable: room.Trays,
		Trays:          make([]Tray, 0, room.Trays),
		Lots:           len(lots),
	}

	work := make([]piece, 0, len(lots)+8)
	for _, lot := range lots {
		layout.Sheets += lot.Sheets
		work = append(work, piece{lotID: lot.ID, sheets: lot.Sheets})
	}

	cut := make([]piece, 0, len(work)+8)
	for at := 0; at < len(work); at++ {
		one := work[at]
		if one.sheets > room.SheetsPerTray {
			half := one.sheets / 2
			work = append(work,
				piece{lotID: one.lotID, sheets: half},
				piece{lotID: one.lotID, sheets: one.sheets - half})
			// Both halves went on the end of the list and the walk carries on to
			// them; the piece that was cut is not a tray itself.
			continue
		}
		cut = append(cut, one)
	}

	sort.SliceStable(cut, func(i, j int) bool {
		if cut[i].lotID != cut[j].lotID {
			return cut[i].lotID < cut[j].lotID
		}
		return cut[i].sheets > cut[j].sheets
	})
	for i, one := range cut {
		layout.Covered += one.sheets
		layout.Trays = append(layout.Trays, Tray{
			Index:  i + 1,
			LotID:  one.lotID,
			Sheets: one.sheets,
			Shelf:  i%model.Shelves + 1,
		})
	}
	layout.Over = len(layout.Trays) > room.Trays
	return layout, nil
}

// TraysFor returns how many trays one lot needs in a room.
func (s *Service) TraysFor(lotID, roomID string) (int, error) {
	lot, err := s.store.Lot(lotID)
	if err != nil {
		return 0, err
	}
	room, err := s.store.Room(roomID)
	if err != nil {
		return 0, err
	}
	if room.SheetsPerTray <= 0 {
		return 0, errs.New(errs.CodeBadRequest, "room %s holds no sheets per tray", room.ID)
	}
	trays := lot.Sheets / room.SheetsPerTray
	if lot.Sheets%room.SheetsPerTray != 0 {
		trays++
	}
	return trays, nil
}

// Row is how full one room is.
type Row struct {
	RoomID string `json:"room_id"`
	// Name is what the workshop calls the room.
	Name string `json:"name"`
	// Kind says what the room is used for.
	Kind model.RoomKind `json:"kind"`
	// Lots is how many lots sit in the room.
	Lots int `json:"lots"`
	// Trays is how many trays the layout needs.
	Trays int `json:"trays"`
	// TraysAvailable is how many trays the room has.
	TraysAvailable int `json:"trays_available"`
	// Sheets is how many sheets the lots hold between them.
	Sheets int `json:"sheets"`
	// Covered is how many sheets the trays hold between them.
	Covered int `json:"covered"`
	// FullPercent is how much of the room the layout takes up.
	FullPercent int `json:"full_percent"`
	// Over reports whether the layout needs more trays than the room has.
	Over bool `json:"over"`
}

// Rooms returns how full every room is, by identifier.
func (s *Service) Rooms() ([]Row, error) {
	rooms := s.store.ListRooms(store.RoomFilter{})
	out := make([]Row, 0, len(rooms))
	for _, room := range rooms {
		layout, err := s.Of(room.ID)
		if err != nil {
			return nil, err
		}
		row := Row{
			RoomID:         room.ID,
			Name:           room.Name,
			Kind:           room.Kind,
			Lots:           layout.Lots,
			Trays:          len(layout.Trays),
			TraysAvailable: room.Trays,
			Sheets:         layout.Sheets,
			Covered:        layout.Covered,
			Over:           layout.Over,
		}
		if room.Trays > 0 {
			row.FullPercent = len(layout.Trays) * 100 / room.Trays
		}
		out = append(out, row)
	}
	return out, nil
}

// Move puts a lot into a room, refusing the move when the room cannot take it.
func (s *Service) Move(lotID, roomID string) (Layout, error) {
	lot, err := s.store.Lot(lotID)
	if err != nil {
		return Layout{}, err
	}
	if !lot.Alive() {
		return Layout{}, errs.New(errs.CodeLotScrapped, "lot %s was thrown out", lot.ID)
	}
	room, err := s.store.Room(roomID)
	if err != nil {
		return Layout{}, err
	}
	if lot.State == model.LotForcing && room.Kind != model.RoomForce {
		return Layout{}, errs.New(errs.CodeRoomWrongUse,
			"room %s is a %s and lot %s is being forced",
			room.ID, model.RoomKindLabel(room.Kind), lot.ID)
	}

	needed, err := s.TraysFor(lot.ID, room.ID)
	if err != nil {
		return Layout{}, err
	}
	before, err := s.Of(room.ID)
	if err != nil {
		return Layout{}, err
	}
	if lot.RoomID != room.ID && len(before.Trays)+needed > room.Trays {
		return Layout{}, errs.New(errs.CodeRoomFull,
			"room %s has %d tray(s) and %d are already taken; lot %s needs %d",
			room.ID, room.Trays, len(before.Trays), lot.ID, needed)
	}

	if err := s.store.SetLotRoom(lot.ID, room.ID); err != nil {
		return Layout{}, err
	}
	return s.Of(room.ID)
}
