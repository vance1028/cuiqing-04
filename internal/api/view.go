package api

import (
	"cuiqing/internal/model"
)

// LotView is how a lot of eggs is rendered.
type LotView struct {
	ID string `json:"id"`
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
	// ChilledDays is how many days the lot spent in cold storage.
	ChilledDays int `json:"chilled_days"`
	// ChillTempLabel renders the cold room temperature.
	ChillTempLabel string `json:"chill_temp_label"`
	// ChillReady reports whether the lot may go to a forcing room.
	ChillReady bool `json:"chill_ready"`
	// Bathed reports whether the lot was given an acid bath.
	Bathed bool `json:"bathed"`
	// BathMinutes is how long the lot was in the bath, zero when it was not bathed.
	BathMinutes int `json:"bath_minutes"`
	// ForceDay is which day of the forcing schedule the lot is on.
	ForceDay int `json:"force_day"`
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
	// OnTheShelf reports whether the lot sits in a room right now.
	OnTheShelf bool `json:"on_the_shelf"`
	// Done reports whether the lot has finished its run.
	Done bool `json:"done"`
}

// lotView renders one lot.
//
// The acid bath is optional, so the bath fields are only read off the lot once the
// record is known to be there.
func lotView(lot model.Lot) LotView {
	view := LotView{
		ID:             lot.ID,
		Name:           lot.Name,
		Variety:        lot.Variety,
		Origin:         lot.Origin,
		Sheets:         lot.Sheets,
		Eggs:           lot.Eggs(),
		State:          lot.State,
		StateLabel:     model.LotStateLabel(lot.State),
		RoomID:         lot.RoomID,
		ChilledDays:    lot.Chill.Days,
		ChillTempLabel: model.DeciLabel(lot.Chill.TempDeci),
		ChillReady:     lot.ChillOK(),
		Bathed:         lot.Acided(),
		ForceDay:       lot.ForceDay,
		DaysLeft:       lot.DaysLeft(),
		Progress:       lot.Progress(),
		GreenPercent:   lot.GreenPercent,
		HatchPercent:   lot.HatchPercent,
		HatchBand:      lot.HatchBand(),
		OnTheShelf:     lot.OnTheShelf(),
		Done:           lot.Done(),
	}
	if lot.Acid != nil {
		view.BathMinutes = lot.Acid.Minutes
	}
	return view
}

// RoomView is how a room is rendered.
type RoomView struct {
	ID string `json:"id"`
	// Name is what the workshop calls the room.
	Name string `json:"name"`
	// Kind says what the room is used for.
	Kind model.RoomKind `json:"kind"`
	// KindLabel is the label the log prints for that kind.
	KindLabel string `json:"kind_label"`
	// Trays is how many trays the room holds.
	Trays int `json:"trays"`
	// SheetsPerTray is how many sheets fit in one tray.
	SheetsPerTray int `json:"sheets_per_tray"`
	// Sheets is how many sheets the room holds when every tray is full.
	Sheets int `json:"sheets"`
	// TempDeci is the room temperature, in tenths of a degree.
	TempDeci int `json:"temp_deci"`
	// TempLabel renders that temperature the way the log prints it.
	TempLabel string `json:"temp_label"`
	// HumidityPercent is the humidity of the room, in whole percent.
	HumidityPercent int `json:"humidity_percent"`
	// Sensor says whether the room's sensor answers.
	Sensor model.SensorState `json:"sensor"`
	// TempOK reports whether the room sits inside its temperature band.
	TempOK bool `json:"temp_ok"`
	// HumidityOK reports whether the humidity of the room is inside its band.
	HumidityOK bool `json:"humidity_ok"`
	// Answers reports whether the room's sensor answers at all.
	Answers bool `json:"answers"`
}

// roomView renders one room.
func roomView(room model.Room) RoomView {
	return RoomView{
		ID:              room.ID,
		Name:            room.Name,
		Kind:            room.Kind,
		KindLabel:       model.RoomKindLabel(room.Kind),
		Trays:           room.Trays,
		SheetsPerTray:   room.SheetsPerTray,
		Sheets:          room.Sheets(),
		TempDeci:        room.TempDeci,
		TempLabel:       room.TempLabel(),
		HumidityPercent: room.HumidityPercent,
		Sensor:          room.Sensor,
		TempOK:          room.TempOK(),
		HumidityOK:      room.HumidityOK(),
		Answers:         room.Answers(),
	}
}

// LightView is how one hour of the lighting day is rendered.
type LightView struct {
	// HourOffset is the hour of the schedule that was asked for.
	HourOffset int `json:"hour_offset"`
	// HourOfDay is which hour of the lighting day it falls on.
	HourOfDay int `json:"hour_of_day"`
	// Light says whether the lamps are on.
	Light model.Light `json:"light"`
	// Label is the label the log prints for that half of the day.
	Label string `json:"label"`
}
