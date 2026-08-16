// Package card builds the card the workshop keeps on a lot of eggs.
//
// A card gathers everything about one lot onto a single sheet: what it is, the cold
// storage it has had, the acid bath it was given, where it is in the forcing schedule
// and how it hatched. Only some lots are given an acid bath, so the bath is an
// optional pointer on the lot and every read of it has to be guarded; a card of a lot
// that was never bathed still has to print, with the bath shown as absent.
package card

import (
	"cuiqing/internal/chill"
	"cuiqing/internal/force"
	"cuiqing/internal/model"
	"cuiqing/internal/store"
)

// Service builds the cards.
type Service struct {
	store *store.Store
	chill *chill.Service
}

// New builds a card service.
func New(st *store.Store, chills *chill.Service) *Service {
	return &Service{store: st, chill: chills}
}

// Bath is the acid bath half of a card.
type Bath struct {
	// Given reports whether the lot was given a bath at all.
	Given bool `json:"given"`
	// Minutes is how long the lot was in the bath, zero when it was not bathed.
	Minutes int `json:"minutes"`
	// Gravity is the specific gravity of the bath, in thousandths.
	Gravity int `json:"gravity"`
	// TempDeci is the bath temperature, in tenths of a degree.
	TempDeci int `json:"temp_deci"`
	// TempLabel renders that temperature the way the log prints it.
	TempLabel string `json:"temp_label"`
	// GravityLabel renders the specific gravity the way the log prints it.
	GravityLabel string `json:"gravity_label"`
	// Label is what the card prints on the bath line.
	Label string `json:"label"`
}

// bathOf reads the acid bath half off a lot.
//
// A lot that was never bathed carries no bath record at all, so the pointer is
// checked before anything is read off it and an absent bath is reported as such.
func bathOf(lot model.Lot) Bath {
	if lot.Acid == nil {
		return Bath{Given: false, Label: "未浸酸"}
	}
	acid := *lot.Acid
	return Bath{
		Given:        true,
		Minutes:      acid.Minutes,
		Gravity:      acid.Gravity,
		TempDeci:     acid.TempDeci,
		TempLabel:    model.DeciLabel(acid.TempDeci),
		GravityLabel: gravityLabel(acid.Gravity),
		Label: "浸酸 " + itoa(acid.Minutes) + " 分钟，比重 " +
			gravityLabel(acid.Gravity) + "，" + model.DeciLabel(acid.TempDeci),
	}
}

// gravityLabel renders a specific gravity held in thousandths.
func gravityLabel(gravity int) string {
	whole := gravity / 1000
	rest := gravity % 1000
	out := itoa(whole) + "."
	for _, place := range []int{100, 10, 1} {
		out += itoa(rest / place % 10)
	}
	return out
}

// Card is everything the workshop keeps on one lot.
type Card struct {
	LotID string `json:"lot_id"`
	// Name is what the workshop calls the lot.
	Name string `json:"name"`
	// Variety is the cross the eggs came from.
	Variety string `json:"variety"`
	// Origin is the farm the lot came from.
	Origin string `json:"origin"`
	// Sheets is how many sheets of eggs the lot holds.
	Sheets int `json:"sheets"`
	// Eggs is how many eggs that comes to.
	Eggs int `json:"eggs"`
	// State says where the lot stands.
	State model.LotState `json:"state"`
	// StateLabel is the label the log prints for that state.
	StateLabel string `json:"state_label"`
	// RoomID is the room the lot sits in, empty when it is in none.
	RoomID string `json:"room_id,omitempty"`
	// Bath is the acid bath half of the card.
	Bath Bath `json:"bath"`
	// Chill is the cold storage half of the card.
	Chill chill.Verdict `json:"chill"`
	// ForceDay is which day of the forcing schedule the lot is on.
	ForceDay int `json:"force_day"`
	// Stage names the stage that day belongs to, empty before forcing starts.
	Stage model.Stage `json:"stage,omitempty"`
	// StageLabel is the label the log prints for that stage.
	StageLabel string `json:"stage_label,omitempty"`
	// Shelf is which shelf the lot's trays sit on, zero before forcing starts.
	Shelf int `json:"shelf"`
	// DaysLeft is how many days of forcing the lot still has.
	DaysLeft int `json:"days_left"`
	// Progress is how far through the schedule the lot is, in whole percent.
	Progress int `json:"progress"`
	// GreenPercent is how much of the lot has turned blue green.
	GreenPercent int `json:"green_percent"`
	// HatchPercent is how much of the lot hatched.
	HatchPercent int `json:"hatch_percent"`
	// HatchBand grades that hatch rate.
	HatchBand string `json:"hatch_band"`
}

// Of builds the card of one lot.
func (s *Service) Of(lotID string) (Card, error) {
	lot, err := s.store.Lot(lotID)
	if err != nil {
		return Card{}, err
	}

	card := Card{
		LotID:        lot.ID,
		Name:         lot.Name,
		Variety:      lot.Variety,
		Origin:       lot.Origin,
		Sheets:       lot.Sheets,
		Eggs:         lot.Eggs(),
		State:        lot.State,
		StateLabel:   model.LotStateLabel(lot.State),
		RoomID:       lot.RoomID,
		Bath:         bathOf(lot),
		Chill:        chill.VerdictOf(lot),
		ForceDay:     lot.ForceDay,
		DaysLeft:     lot.DaysLeft(),
		Progress:     lot.Progress(),
		GreenPercent: lot.GreenPercent,
		HatchPercent: lot.HatchPercent,
		HatchBand:    lot.HatchBand(),
	}
	if lot.ForceDay > 0 {
		stage := force.StageOf(lot.ForceDay)
		card.Stage = stage
		card.StageLabel = model.StageLabel(stage)
		card.Shelf = force.ShelfAt(lot.ForceDay)
	}
	return card, nil
}

// All builds the card of every lot, by identifier.
func (s *Service) All() ([]Card, error) {
	lots := s.store.ListLots(store.LotFilter{})
	out := make([]Card, 0, len(lots))
	for _, lot := range lots {
		one, err := s.Of(lot.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, nil
}

// Bathed returns the cards of the lots that were given an acid bath, by identifier.
func (s *Service) Bathed() ([]Card, error) {
	all, err := s.All()
	if err != nil {
		return nil, err
	}
	out := make([]Card, 0, len(all))
	for _, one := range all {
		if one.Bath.Given {
			out = append(out, one)
		}
	}
	return out, nil
}

// BathTally is how the acid baths of the station add up.
type BathTally struct {
	// Lots is how many lots were looked at.
	Lots int `json:"lots"`
	// Bathed is how many of them were given a bath.
	Bathed int `json:"bathed"`
	// Plain is how many were not.
	Plain int `json:"plain"`
	// Minutes is how many bath minutes the bathed lots add up to.
	Minutes int `json:"minutes"`
	// MeanGravity is the mean specific gravity of the baths, in thousandths.
	MeanGravity int `json:"mean_gravity"`
}

// BathTallies counts the acid baths of the station.
func (s *Service) BathTallies() (BathTally, error) {
	all, err := s.All()
	if err != nil {
		return BathTally{}, err
	}
	tally := BathTally{Lots: len(all)}
	gravity := 0
	for _, one := range all {
		if !one.Bath.Given {
			tally.Plain++
			continue
		}
		tally.Bathed++
		tally.Minutes += one.Bath.Minutes
		gravity += one.Bath.Gravity
	}
	if tally.Bathed > 0 {
		tally.MeanGravity = gravity / tally.Bathed
	}
	return tally, nil
}

// itoa renders a whole number.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	digits := [20]byte{}
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return sign + string(digits[i:])
}
