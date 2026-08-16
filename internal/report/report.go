// Package report gathers what the other packages know into the views the workshop
// reads.
package report

import (
	"context"
	"sort"

	"cuiqing/internal/card"
	"cuiqing/internal/chill"
	"cuiqing/internal/force"
	"cuiqing/internal/hatch"
	"cuiqing/internal/model"
	"cuiqing/internal/place"
	"cuiqing/internal/probe"
	"cuiqing/internal/store"
	"cuiqing/internal/sweep"
)

// Service builds the reports.
type Service struct {
	store *store.Store
	chill *chill.Service
	place *place.Service
	card  *card.Service
	hatch *hatch.Service
	probe *probe.Service
	sweep *sweep.Service
}

// New builds a report service.
func New(st *store.Store, chills *chill.Service, places *place.Service,
	cards *card.Service, hatches *hatch.Service, probes *probe.Service,
	sweeps *sweep.Service) *Service {
	return &Service{
		store: st, chill: chills, place: places, card: cards,
		hatch: hatches, probe: probes, sweep: sweeps,
	}
}

// Overview is the whole station on one screen.
type Overview struct {
	// Lots is how many lots are on the books.
	Lots int `json:"lots"`
	// Sheets is how many sheets those lots hold between them.
	Sheets int `json:"sheets"`
	// Eggs is how many eggs that comes to.
	Eggs int `json:"eggs"`
	// Chilling is how many lots are in cold storage.
	Chilling int `json:"chilling"`
	// Forcing is how many are being forced.
	Forcing int `json:"forcing"`
	// Greened is how many have turned blue green.
	Greened int `json:"greened"`
	// Hatched is how many have hatched.
	Hatched int `json:"hatched"`
	// Scrapped is how many were thrown out.
	Scrapped int `json:"scrapped"`
	// Bathed is how many were given an acid bath.
	Bathed int `json:"bathed"`
	// ChillReady is how many may go to a forcing room.
	ChillReady int `json:"chill_ready"`
	// Rooms is how many rooms the station has.
	Rooms int `json:"rooms"`
	// ColdRooms is how many of those are cold stores.
	ColdRooms int `json:"cold_rooms"`
	// ForceRooms is how many are forcing rooms.
	ForceRooms int `json:"force_rooms"`
	// Trays is how many trays the station has.
	Trays int `json:"trays"`
	// TraysUsed is how many of those the layouts take up.
	TraysUsed int `json:"trays_used"`
	// SensorsOut is how many rooms have a sensor that does not answer.
	SensorsOut int `json:"sensors_out"`
	// OffBand is how many rooms sit outside the band their kind has to stay in.
	OffBand int `json:"off_band"`
	// MeanHatchPercent is the mean hatch rate of the hatched lots.
	MeanHatchPercent int `json:"mean_hatch_percent"`
	// Varieties is how many varieties are on the books.
	Varieties int `json:"varieties"`
}

// ChilledPercent returns how much of the station is in cold storage.
func (o Overview) ChilledPercent() int {
	if o.Lots == 0 {
		return 0
	}
	return o.Chilling * 100 / o.Lots
}

// TrayPercent returns how full the station's trays are.
func (o Overview) TrayPercent() int {
	if o.Trays == 0 {
		return 0
	}
	return o.TraysUsed * 100 / o.Trays
}

// Overview gathers the whole station.
func (s *Service) Overview() (Overview, error) {
	lots := s.store.ListLots(store.LotFilter{})
	out := Overview{Lots: len(lots)}
	for _, lot := range lots {
		out.Sheets += lot.Sheets
		out.Eggs += lot.Eggs()
		if lot.Acided() {
			out.Bathed++
		}
		switch lot.State {
		case model.LotChilled:
			out.Chilling++
		case model.LotForcing:
			out.Forcing++
		case model.LotGreened:
			out.Greened++
		case model.LotHatched:
			out.Hatched++
		case model.LotScrapped:
			out.Scrapped++
		}
		if lot.ChillOK() {
			out.ChillReady++
		}
	}

	rooms := s.store.ListRooms(store.RoomFilter{})
	out.Rooms = len(rooms)
	for _, room := range rooms {
		switch room.Kind {
		case model.RoomCold:
			out.ColdRooms++
		case model.RoomForce:
			out.ForceRooms++
		}
		out.Trays += room.Trays
		if !room.Answers() {
			out.SensorsOut++
		}
		if !room.TempOK() || !room.HumidityOK() {
			out.OffBand++
		}
	}

	rows, err := s.place.Rooms()
	if err != nil {
		return Overview{}, err
	}
	for _, row := range rows {
		out.TraysUsed += row.Trays
	}

	out.MeanHatchPercent = s.hatch.Sum().MeanHatchPercent
	out.Varieties = len(s.store.Varieties())
	return out, nil
}

// LotRow is one line of the lot report.
type LotRow struct {
	LotID string `json:"lot_id"`
	// Name is what the workshop calls the lot.
	Name string `json:"name"`
	// Variety is the cross the eggs came from.
	Variety string `json:"variety"`
	// Sheets is how many sheets of eggs the lot holds.
	Sheets int `json:"sheets"`
	// State says where the lot stands.
	State model.LotState `json:"state"`
	// StateLabel is the label the log prints for that state.
	StateLabel string `json:"state_label"`
	// RoomID is the room the lot sits in, empty when it is in none.
	RoomID string `json:"room_id,omitempty"`
	// ChilledDays is how many days the lot spent in cold storage.
	ChilledDays int `json:"chilled_days"`
	// ChillReady reports whether the lot may go to a forcing room.
	ChillReady bool `json:"chill_ready"`
	// Bathed reports whether the lot was given an acid bath.
	Bathed bool `json:"bathed"`
	// BathLabel is what the report prints on the bath line.
	BathLabel string `json:"bath_label"`
	// ForceDay is which day of the forcing schedule the lot is on.
	ForceDay int `json:"force_day"`
	// Progress is how far through the schedule the lot is, in whole percent.
	Progress int `json:"progress"`
	// HatchPercent is how much of the lot hatched.
	HatchPercent int `json:"hatch_percent"`
}

// Lots returns one line per lot, by identifier.
func (s *Service) Lots() ([]LotRow, error) {
	cards, err := s.card.All()
	if err != nil {
		return nil, err
	}
	out := make([]LotRow, 0, len(cards))
	for _, one := range cards {
		out = append(out, LotRow{
			LotID:        one.LotID,
			Name:         one.Name,
			Variety:      one.Variety,
			Sheets:       one.Sheets,
			State:        one.State,
			StateLabel:   one.StateLabel,
			RoomID:       one.RoomID,
			ChilledDays:  one.Chill.Days,
			ChillReady:   one.Chill.Ready,
			Bathed:       one.Bath.Given,
			BathLabel:    one.Bath.Label,
			ForceDay:     one.ForceDay,
			Progress:     one.Progress,
			HatchPercent: one.HatchPercent,
		})
	}
	return out, nil
}

// Cards returns the card of every lot.
func (s *Service) Cards() ([]card.Card, error) {
	return s.card.All()
}

// Card returns the card of one lot.
func (s *Service) Card(lotID string) (card.Card, error) {
	return s.card.Of(lotID)
}

// BathTallies counts the acid baths of the station.
func (s *Service) BathTallies() (card.BathTally, error) {
	return s.card.BathTallies()
}

// ChillVerdicts returns the cold storage verdict of every lot.
func (s *Service) ChillVerdicts() []chill.Verdict {
	return s.chill.All()
}

// ChillTallies counts the lots by cold storage verdict.
func (s *Service) ChillTallies() chill.Tally {
	return s.chill.Tallies()
}

// Schedule returns the whole forcing schedule.
func (s *Service) Schedule() []force.Step {
	return force.Schedule()
}

// Rooms returns how full every room is.
func (s *Service) Rooms() ([]place.Row, error) {
	return s.place.Rooms()
}

// Layout returns the layout of one room.
func (s *Service) Layout(roomID string) (place.Layout, error) {
	return s.place.Of(roomID)
}

// HatchRows returns how every hatched lot did.
func (s *Service) HatchRows() []hatch.Row {
	return s.hatch.All()
}

// HatchBands counts the hatched lots by grade.
func (s *Service) HatchBands() []hatch.Band {
	return s.hatch.Bands()
}

// HatchVarieties returns how every variety did.
func (s *Service) HatchVarieties() []hatch.VarietyRow {
	return s.hatch.Varieties()
}

// HatchTotals adds the hatched lots up.
func (s *Service) HatchTotals() hatch.Totals {
	return s.hatch.Sum()
}

// Worst returns the hatched lots that graded below good.
func (s *Service) Worst() []hatch.Row {
	return s.hatch.Worst()
}

// Climate reads the sensor of every room.
func (s *Service) Climate(ctx context.Context) ([]probe.Row, error) {
	return s.probe.Round(ctx)
}

// Readings returns the readings of one room, or of every room when roomID is empty.
func (s *Service) Readings(roomID string) []model.Reading {
	return s.store.Readings(roomID)
}

// SweepTotals returns what the rounds have come to.
func (s *Service) SweepTotals() sweep.Totals {
	return s.sweep.Sum()
}

// Round walks every room.
func (s *Service) Round(ctx context.Context) (sweep.Round, error) {
	return s.sweep.Round(ctx)
}

// VarietyRow is one line of the variety report.
type VarietyRow struct {
	Variety string `json:"variety"`
	// Lots is how many lots of the variety are on the books.
	Lots int `json:"lots"`
	// Sheets is how many sheets those lots hold between them.
	Sheets int `json:"sheets"`
	// Bathed is how many of them were given an acid bath.
	Bathed int `json:"bathed"`
	// Hatched is how many of them have hatched.
	Hatched int `json:"hatched"`
}

// Varieties returns one line per variety, by name.
func (s *Service) Varieties() []VarietyRow {
	rows := map[string]*VarietyRow{}
	for _, lot := range s.store.ListLots(store.LotFilter{}) {
		one, ok := rows[lot.Variety]
		if !ok {
			one = &VarietyRow{Variety: lot.Variety}
			rows[lot.Variety] = one
		}
		one.Lots++
		one.Sheets += lot.Sheets
		if lot.Acided() {
			one.Bathed++
		}
		if lot.State == model.LotHatched {
			one.Hatched++
		}
	}
	out := make([]VarietyRow, 0, len(rows))
	for _, one := range rows {
		out = append(out, *one)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Variety < out[j].Variety })
	return out
}

// StateRow is how many lots sit in one state.
type StateRow struct {
	State model.LotState `json:"state"`
	// Label is the label the log prints for that state.
	Label string `json:"label"`
	// Lots is how many lots sit in it.
	Lots int `json:"lots"`
	// Sheets is how many sheets those lots hold between them.
	Sheets int `json:"sheets"`
}

// States counts the lots by state, in the order a lot moves through them.
func (s *Service) States() []StateRow {
	counts := map[model.LotState]*StateRow{}
	for _, state := range model.LotStates() {
		counts[state] = &StateRow{State: state, Label: model.LotStateLabel(state)}
	}
	for _, lot := range s.store.ListLots(store.LotFilter{}) {
		row, ok := counts[lot.State]
		if !ok {
			continue
		}
		row.Lots++
		row.Sheets += lot.Sheets
	}
	out := make([]StateRow, 0, len(counts))
	for _, state := range model.LotStates() {
		out = append(out, *counts[state])
	}
	return out
}
