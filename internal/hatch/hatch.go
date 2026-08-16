// Package hatch adds up how the lots of the station hatched.
package hatch

import (
	"sort"

	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/store"
)

// Service adds up the hatch rates.
type Service struct {
	store *store.Store
}

// New builds a hatch service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Row is how one lot hatched.
type Row struct {
	LotID string `json:"lot_id"`
	// Name is what the workshop calls the lot.
	Name string `json:"name"`
	// Variety is the cross the eggs came from.
	Variety string `json:"variety"`
	// Sheets is how many sheets of eggs the lot holds.
	Sheets int `json:"sheets"`
	// GreenPercent is how much of the lot turned blue green.
	GreenPercent int `json:"green_percent"`
	// HatchPercent is how much of the lot hatched.
	HatchPercent int `json:"hatch_percent"`
	// Band grades that hatch rate.
	Band string `json:"band"`
	// Eggs is how many eggs the lot holds.
	Eggs int `json:"eggs"`
	// Hatched is how many of those hatched.
	Hatched int `json:"hatched"`
	// Bathed reports whether the lot was given an acid bath.
	Bathed bool `json:"bathed"`
}

// rowOf builds the row of one lot.
func rowOf(lot model.Lot) Row {
	return Row{
		LotID:        lot.ID,
		Name:         lot.Name,
		Variety:      lot.Variety,
		Sheets:       lot.Sheets,
		GreenPercent: lot.GreenPercent,
		HatchPercent: lot.HatchPercent,
		Band:         lot.HatchBand(),
		Eggs:         lot.Eggs(),
		Hatched:      lot.Eggs() * lot.HatchPercent / 100,
		Bathed:       lot.Acided(),
	}
}

// Of returns how one lot hatched.
func (s *Service) Of(lotID string) (Row, error) {
	lot, err := s.store.Lot(lotID)
	if err != nil {
		return Row{}, err
	}
	if lot.HatchPercent == 0 {
		return Row{}, errs.New(errs.CodeLotIdle, "lot %s has not hatched", lot.ID)
	}
	return rowOf(lot), nil
}

// All returns how every hatched lot did, the best first then by identifier.
func (s *Service) All() []Row {
	lots := s.store.ListLots(store.LotFilter{})
	out := make([]Row, 0, len(lots))
	for _, lot := range lots {
		if lot.HatchPercent == 0 {
			continue
		}
		out = append(out, rowOf(lot))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].HatchPercent != out[j].HatchPercent {
			return out[i].HatchPercent > out[j].HatchPercent
		}
		return out[i].LotID < out[j].LotID
	})
	return out
}

// Band is how many lots fall into one grade of hatch rate.
type Band struct {
	// Name is the grade.
	Name string `json:"name"`
	// Label is the label the log prints for it.
	Label string `json:"label"`
	// Lots is how many lots grade to it.
	Lots int `json:"lots"`
	// Sheets is how many sheets those lots hold between them.
	Sheets int `json:"sheets"`
}

// Bands counts the hatched lots by grade, the best grade first.
func (s *Service) Bands() []Band {
	counts := map[string]*Band{}
	order := []string{"good", "fair", "poor"}
	labels := map[string]string{"good": "优", "fair": "良", "poor": "差"}
	for _, name := range order {
		counts[name] = &Band{Name: name, Label: labels[name]}
	}
	for _, row := range s.All() {
		band, ok := counts[row.Band]
		if !ok {
			continue
		}
		band.Lots++
		band.Sheets += row.Sheets
	}
	out := make([]Band, 0, len(order))
	for _, name := range order {
		out = append(out, *counts[name])
	}
	return out
}

// VarietyRow is how one variety did.
type VarietyRow struct {
	Variety string `json:"variety"`
	// Lots is how many lots of the variety hatched.
	Lots int `json:"lots"`
	// Sheets is how many sheets those lots hold between them.
	Sheets int `json:"sheets"`
	// MeanHatchPercent is the mean hatch rate of those lots, in whole percent.
	MeanHatchPercent int `json:"mean_hatch_percent"`
	// BestLotID is the lot of the variety that hatched best.
	BestLotID string `json:"best_lot_id"`
}

// Varieties returns how every variety did, by name.
func (s *Service) Varieties() []VarietyRow {
	rows := map[string]*VarietyRow{}
	sums := map[string]int{}
	best := map[string]int{}
	for _, row := range s.All() {
		one, ok := rows[row.Variety]
		if !ok {
			one = &VarietyRow{Variety: row.Variety}
			rows[row.Variety] = one
		}
		one.Lots++
		one.Sheets += row.Sheets
		sums[row.Variety] += row.HatchPercent
		if row.HatchPercent > best[row.Variety] {
			best[row.Variety] = row.HatchPercent
			one.BestLotID = row.LotID
		}
	}
	out := make([]VarietyRow, 0, len(rows))
	for name, one := range rows {
		if one.Lots > 0 {
			one.MeanHatchPercent = sums[name] / one.Lots
		}
		out = append(out, *one)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Variety < out[j].Variety })
	return out
}

// Totals is how the whole station hatched.
type Totals struct {
	// Lots is how many lots hatched.
	Lots int `json:"lots"`
	// Sheets is how many sheets those lots hold between them.
	Sheets int `json:"sheets"`
	// Eggs is how many eggs that comes to.
	Eggs int `json:"eggs"`
	// Hatched is how many of those hatched.
	Hatched int `json:"hatched"`
	// MeanHatchPercent is the mean hatch rate, in whole percent.
	MeanHatchPercent int `json:"mean_hatch_percent"`
	// BestLotID is the lot that hatched best.
	BestLotID string `json:"best_lot_id,omitempty"`
	// WorstLotID is the lot that hatched worst.
	WorstLotID string `json:"worst_lot_id,omitempty"`
	// Good is how many lots graded good.
	Good int `json:"good"`
	// Poor is how many graded poor.
	Poor int `json:"poor"`
}

// Sum adds the hatched lots up.
func (s *Service) Sum() Totals {
	rows := s.All()
	totals := Totals{}
	sum := 0
	for _, row := range rows {
		totals.Lots++
		totals.Sheets += row.Sheets
		totals.Eggs += row.Eggs
		totals.Hatched += row.Hatched
		sum += row.HatchPercent
		switch row.Band {
		case "good":
			totals.Good++
		case "poor":
			totals.Poor++
		}
	}
	if totals.Lots > 0 {
		totals.MeanHatchPercent = sum / totals.Lots
		totals.BestLotID = rows[0].LotID
		totals.WorstLotID = rows[len(rows)-1].LotID
	}
	return totals
}

// Worst returns the hatched lots that graded below good, the worst first.
func (s *Service) Worst() []Row {
	rows := s.All()
	out := make([]Row, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].HatchPercent < model.HatchGood {
			out = append(out, rows[i])
		}
	}
	return out
}
