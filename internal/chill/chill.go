// Package chill works out whether the cold storage of a lot is fit to force.
//
// Eggs are held cold to hold them back. Too few days and they have not finished
// resting; too many and they weaken; held too warm and the resting does not count.
// A lot that fails any of those three is held back from the forcing rooms.
package chill

import (
	"sort"

	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/store"
)

// Service works out the cold storage of the lots.
type Service struct {
	store *store.Store
}

// New builds a chill service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Verdict is what the cold storage of one lot amounts to.
type Verdict struct {
	LotID string `json:"lot_id"`
	// Days is how many days the lot spent in cold storage.
	Days int `json:"days"`
	// TempDeci is the cold room temperature, in tenths of a degree.
	TempDeci int `json:"temp_deci"`
	// TempLabel renders that temperature the way the log prints it.
	TempLabel string `json:"temp_label"`
	// Short reports whether the lot has had too few days.
	Short bool `json:"short"`
	// Long reports whether the lot has had too many.
	Long bool `json:"long"`
	// Warm reports whether the lot was held outside the cold band.
	Warm bool `json:"warm"`
	// Ready reports whether the lot may go to a forcing room.
	Ready bool `json:"ready"`
	// DaysShort is how many more days the lot needs, zero when it needs none.
	DaysShort int `json:"days_short"`
	// Note is the human readable summary the log prints.
	Note string `json:"note"`
}

// VerdictOf works out the cold storage of one lot.
func VerdictOf(lot model.Lot) Verdict {
	verdict := Verdict{
		LotID:     lot.ID,
		Days:      lot.Chill.Days,
		TempDeci:  lot.Chill.TempDeci,
		TempLabel: model.DeciLabel(lot.Chill.TempDeci),
		Short:     lot.ChillShort(),
		Long:      lot.ChillLong(),
		Warm:      lot.ChillWarm(),
	}
	verdict.Ready = lot.ChillOK()
	if verdict.Short {
		verdict.DaysShort = model.ChillMinDays - lot.Chill.Days
	}
	verdict.Note = note(verdict)
	return verdict
}

// note renders the summary of a verdict.
func note(verdict Verdict) string {
	switch {
	case verdict.Warm:
		return "冷藏温度越限 " + verdict.TempLabel
	case verdict.Short:
		return "冷藏不足，还差 " + itoa(verdict.DaysShort) + " 天"
	case verdict.Long:
		return "冷藏超期 " + itoa(verdict.Days-model.ChillMaxDays) + " 天"
	default:
		return "冷藏合格 " + itoa(verdict.Days) + " 天"
	}
}

// Of works out the cold storage of one lot of the station.
func (s *Service) Of(lotID string) (Verdict, error) {
	lot, err := s.store.Lot(lotID)
	if err != nil {
		return Verdict{}, err
	}
	return VerdictOf(lot), nil
}

// All works out the cold storage of every lot, by identifier.
func (s *Service) All() []Verdict {
	lots := s.store.ListLots(store.LotFilter{})
	out := make([]Verdict, 0, len(lots))
	for _, lot := range lots {
		out = append(out, VerdictOf(lot))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LotID < out[j].LotID })
	return out
}

// Blocking reports why a lot may not go to a forcing room, or nil when it may.
func (s *Service) Blocking(lotID string) error {
	lot, err := s.store.Lot(lotID)
	if err != nil {
		return err
	}
	switch {
	case lot.State == model.LotScrapped:
		return errs.New(errs.CodeLotScrapped, "lot %s was thrown out", lot.ID)
	case lot.ChillWarm():
		return errs.New(errs.CodeChillWarm, "lot %s was held at %s",
			lot.ID, model.DeciLabel(lot.Chill.TempDeci))
	case lot.ChillShort():
		return errs.New(errs.CodeChillShort, "lot %s has only %d chilled day(s)",
			lot.ID, lot.Chill.Days)
	case lot.ChillLong():
		return errs.New(errs.CodeChillLong, "lot %s has %d chilled day(s)",
			lot.ID, lot.Chill.Days)
	default:
		return nil
	}
}

// Ready reports whether one lot may go to a forcing room right now.
func (s *Service) Ready(lotID string) (bool, error) {
	if err := s.Blocking(lotID); err != nil {
		if errs.NotFound(err) {
			return false, err
		}
		return false, nil
	}
	return true, nil
}

// Tally is how many lots fall into each cold storage verdict.
type Tally struct {
	// Lots is how many lots were looked at.
	Lots int `json:"lots"`
	// Ready is how many of them may go to a forcing room.
	Ready int `json:"ready"`
	// Short is how many have had too few days.
	Short int `json:"short"`
	// Long is how many have had too many.
	Long int `json:"long"`
	// Warm is how many were held outside the cold band.
	Warm int `json:"warm"`
	// Days is how many chilled days the lots add up to.
	Days int `json:"days"`
}

// Tallies counts the lots by cold storage verdict.
func (s *Service) Tallies() Tally {
	tally := Tally{}
	for _, verdict := range s.All() {
		tally.Lots++
		tally.Days += verdict.Days
		if verdict.Ready {
			tally.Ready++
		}
		if verdict.Short {
			tally.Short++
		}
		if verdict.Long {
			tally.Long++
		}
		if verdict.Warm {
			tally.Warm++
		}
	}
	return tally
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
