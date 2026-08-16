// Package probe reads the temperature and humidity sensors of the rooms.
//
// A sensor is hardware and sometimes answers late, so a read that failed for a
// reason worth another go is tried once more. A read that fails twice keeps two
// failures: the one the last attempt ended with, which is what the read failed for,
// and the one the first attempt ended with, which is only there so the log can show
// how the read went. Unwrap has to hand back the former: it is the failure callers
// classify against, and handing back the transient one the read already recovered
// from would classify the read as a problem that is over.
package probe

import (
	"context"
	"sort"

	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/store"
)

// Attempts is how many times one read may go to the sensor.
const Attempts = 2

// ReadError says a room's sensor could not be read.
type ReadError struct {
	// RoomID is the room whose sensor was read.
	RoomID string
	// Tries is how many times the sensor was read.
	Tries int
	// Cause is the failure the last attempt ended with. This is what the read
	// failed for.
	Cause error
	// First is the failure the first attempt ended with. On a read that only took
	// one attempt it is the same failure as Cause; on a retried read it is the
	// transient failure that made the read try again, and it is kept for the log
	// only.
	First error
}

// Error renders the failure.
func (e *ReadError) Error() string {
	if e == nil {
		return "<nil>"
	}
	head := "read room " + e.RoomID
	if e.Cause != nil {
		head += ": " + e.Cause.Error()
	}
	if e.Tries > 1 && e.First != nil && e.First != e.Cause {
		head += " (first attempt: " + e.First.Error() + ")"
	}
	return head
}

// Unwrap hands back the failure the read failed for, so callers can classify it.
func (e *ReadError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// Retried reports whether the read went to the sensor more than once.
func (e *ReadError) Retried() bool {
	return e != nil && e.Tries > 1
}

// Service reads the sensors.
type Service struct {
	store *store.Store
	// minute counts the reads so every reading carries when it was taken.
	minute int
}

// New builds a probe service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// attempt goes to the sensor of one room once.
//
// The sensor state of the room decides what comes back: a sensor that is gone never
// answers, a busy one refuses the first attempt and answers the second, and a good
// one answers straight away.
func (s *Service) attempt(room model.Room, try int) (model.Reading, error) {
	switch room.Sensor {
	case model.SensorGone:
		return model.Reading{}, errs.New(errs.CodeSensorGone,
			"the sensor of room %s does not answer", room.ID)
	case model.SensorBusy:
		if try == 1 {
			return model.Reading{}, errs.New(errs.CodeSensorBusy,
				"the sensor of room %s is busy", room.ID)
		}
	}
	return model.Reading{
		RoomID:          room.ID,
		TempDeci:        room.TempDeci,
		HumidityPercent: room.HumidityPercent,
		Attempts:        try,
	}, nil
}

// check reports whether a reading is inside the band its room has to stay in.
func check(room model.Room, reading model.Reading) error {
	switch room.Kind {
	case model.RoomCold:
		if reading.TempDeci < model.ChillTempFloorDeci ||
			reading.TempDeci > model.ChillTempCeilingDeci {
			return errs.New(errs.CodeTempOutOfBand,
				"cold store %s reads %s", room.ID, model.DeciLabel(reading.TempDeci))
		}
	case model.RoomForce:
		if reading.TempDeci < model.ForceTempFloorDeci ||
			reading.TempDeci > model.ForceTempCeilingDeci {
			return errs.New(errs.CodeTempOutOfBand,
				"forcing room %s reads %s", room.ID, model.DeciLabel(reading.TempDeci))
		}
		if reading.HumidityPercent < model.HumidityFloor ||
			reading.HumidityPercent > model.HumidityCeiling {
			return errs.New(errs.CodeHumidityOutOfBand,
				"forcing room %s reads %d%% humidity", room.ID, reading.HumidityPercent)
		}
	}
	return nil
}

// Read reads the sensor of one room and books what it read.
//
// A failure that is worth another go is tried once more. A read that fails comes
// back as a *ReadError carrying both attempts.
func (s *Service) Read(ctx context.Context, roomID string) (model.Reading, error) {
	room, err := s.store.Room(roomID)
	if err != nil {
		return model.Reading{}, err
	}
	if err := ctx.Err(); err != nil {
		return model.Reading{}, errs.Wrap(errs.CodeCancelled, err, "read: the caller is gone")
	}

	var first error
	for try := 1; try <= Attempts; try++ {
		reading, err := s.attempt(room, try)
		if err == nil {
			err = check(room, reading)
			if err == nil {
				s.minute++
				reading.Minute = s.minute
				s.store.AppendReading(reading)
				return reading, nil
			}
		}
		if first == nil {
			first = err
		}
		if !errs.Retryable(err) || try == Attempts {
			return model.Reading{}, &ReadError{
				RoomID: room.ID,
				Tries:  try,
				Cause:  err,
				First:  first,
			}
		}
	}
	return model.Reading{}, &ReadError{
		RoomID: room.ID,
		Tries:  Attempts,
		Cause:  first,
		First:  first,
	}
}

// Row is what one room's sensor last read.
type Row struct {
	RoomID string `json:"room_id"`
	// Name is what the workshop calls the room.
	Name string `json:"name"`
	// Kind says what the room is used for.
	Kind model.RoomKind `json:"kind"`
	// TempDeci is the temperature that was read, in tenths of a degree.
	TempDeci int `json:"temp_deci"`
	// TempLabel renders that temperature the way the log prints it.
	TempLabel string `json:"temp_label"`
	// HumidityPercent is the humidity that was read, in whole percent.
	HumidityPercent int `json:"humidity_percent"`
	// Tries is how many attempts the read took.
	Tries int `json:"tries"`
	// Code is the code of the failure the read ended with, empty when it went
	// through.
	Code errs.Code `json:"code,omitempty"`
	// Detail is the human readable part of that failure.
	Detail string `json:"detail,omitempty"`
}

// Round reads the sensor of every room and hands back one row each, by identifier.
func (s *Service) Round(ctx context.Context) ([]Row, error) {
	rooms := s.store.ListRooms(store.RoomFilter{})
	out := make([]Row, 0, len(rooms))
	for _, room := range rooms {
		if err := ctx.Err(); err != nil {
			return out, errs.Wrap(errs.CodeCancelled, err, "round: the caller is gone")
		}
		row := Row{
			RoomID: room.ID,
			Name:   room.Name,
			Kind:   room.Kind,
		}
		reading, err := s.Read(ctx, room.ID)
		if err != nil {
			row.Code = errs.CodeOf(err)
			row.Detail = errs.DetailOf(err)
			var readErr *ReadError
			if as(err, &readErr) {
				row.Tries = readErr.Tries
			}
			out = append(out, row)
			continue
		}
		row.TempDeci = reading.TempDeci
		row.TempLabel = reading.TempLabel()
		row.HumidityPercent = reading.HumidityPercent
		row.Tries = reading.Attempts
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RoomID < out[j].RoomID })
	return out, nil
}

// as is errors.As spelled out for a *ReadError so the import list stays small.
func as(err error, target **ReadError) bool {
	for err != nil {
		if readErr, ok := err.(*ReadError); ok {
			*target = readErr
			return true
		}
		type unwrapper interface{ Unwrap() error }
		next, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = next.Unwrap()
	}
	return false
}
