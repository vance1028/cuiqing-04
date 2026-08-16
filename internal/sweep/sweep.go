// Package sweep walks every room of the station in one round.
//
// The rooms are walked side by side, one goroutine each, and a wait group holds the
// round open until the last of them is finished. Every goroutine has to count itself
// off that wait group exactly once: counting off twice drives the counter below zero
// and panics with "sync: negative WaitGroup counter", so the count off is written
// once, with defer, and on no other path.
package sweep

import (
	"context"
	"sort"
	"sync"

	"cuiqing/internal/errs"
	"cuiqing/internal/force"
	"cuiqing/internal/model"
	"cuiqing/internal/probe"
	"cuiqing/internal/store"
)

// Service walks the rooms.
type Service struct {
	store *store.Store
	probe *probe.Service

	// mu guards the running totals.
	mu sync.Mutex
	// rounds is how many rounds have been walked.
	rounds int
	// walked is how many rooms those rounds looked at.
	walked int
	// skipped is how many rooms those rounds passed over.
	skipped int
}

// New builds a sweep service.
func New(st *store.Store, probes *probe.Service) *Service {
	return &Service{store: st, probe: probes}
}

// RoomResult is what one room of a round came to.
type RoomResult struct {
	RoomID string `json:"room_id"`
	// Name is what the workshop calls the room.
	Name string `json:"name"`
	// Kind says what the room is used for.
	Kind model.RoomKind `json:"kind"`
	// Skipped reports whether the room was passed over because it holds nothing.
	Skipped bool `json:"skipped"`
	// Lots is how many lots sit in the room.
	Lots int `json:"lots"`
	// Sheets is how many sheets those lots hold between them.
	Sheets int `json:"sheets"`
	// TempDeci is the temperature the sensor read, in tenths of a degree.
	TempDeci int `json:"temp_deci"`
	// TempLabel renders that temperature the way the log prints it.
	TempLabel string `json:"temp_label"`
	// HumidityPercent is the humidity the sensor read, in whole percent.
	HumidityPercent int `json:"humidity_percent"`
	// OffTarget is how far the room sits from what the schedule asks for, in tenths
	// of a degree; a positive number means the room is too warm.
	OffTarget int `json:"off_target"`
	// OnTarget reports whether the room is close enough to what the schedule asks.
	OnTarget bool `json:"on_target"`
	// Code is the code of the failure the room ended with, empty when it went
	// through.
	Code errs.Code `json:"code,omitempty"`
	// Detail is the human readable part of that failure.
	Detail string `json:"detail,omitempty"`
}

// Round is what one whole round came to.
type Round struct {
	// Rooms lists what every room came to, by identifier.
	Rooms []RoomResult `json:"rooms"`
	// Looked is how many rooms were looked at.
	Looked int `json:"looked"`
	// Skipped is how many were passed over.
	Skipped int `json:"skipped"`
	// Failed is how many ended with a failure.
	Failed int `json:"failed"`
	// OffTarget is how many sit outside what the schedule asks for.
	OffTarget int `json:"off_target"`
	// Lots is how many lots the round covered.
	Lots int `json:"lots"`
	// Sheets is how many sheets those lots hold between them.
	Sheets int `json:"sheets"`
}

// Clean reports whether every room of the round came through.
func (r Round) Clean() bool {
	return r.Failed == 0 && r.OffTarget == 0
}

// passedOver is what a room that holds nothing comes to.
//
// There is nothing on its shelves to be too warm for, so its sensor is not read.
func passedOver(room model.Room) RoomResult {
	return RoomResult{
		RoomID:  room.ID,
		Name:    room.Name,
		Kind:    room.Kind,
		Skipped: true,
	}
}

// walkRoom looks at one room that holds something and hands back what it came to.
func (s *Service) walkRoom(ctx context.Context, room model.Room, lots []model.Lot) RoomResult {
	result := RoomResult{
		RoomID: room.ID,
		Name:   room.Name,
		Kind:   room.Kind,
		Lots:   len(lots),
	}
	for _, lot := range lots {
		result.Sheets += lot.Sheets
	}

	reading, err := s.probe.Read(ctx, room.ID)
	if err != nil {
		result.Code = errs.CodeOf(err)
		result.Detail = errs.DetailOf(err)
		return result
	}
	result.TempDeci = reading.TempDeci
	result.TempLabel = reading.TempLabel()
	result.HumidityPercent = reading.HumidityPercent

	day := 0
	for _, lot := range lots {
		if lot.ForceDay > day {
			day = lot.ForceDay
		}
	}
	if room.Kind == model.RoomForce && day > 0 {
		result.OffTarget = force.Off(day, room)
		result.OnTarget = force.OnTarget(day, room)
	} else {
		result.OnTarget = room.TempOK()
	}
	return result
}

// Round walks every room of the station side by side.
//
// One goroutine per room, and each of them counts itself off the wait group exactly
// once through the deferred call below, whichever way it leaves.
func (s *Service) Round(ctx context.Context) (Round, error) {
	if err := ctx.Err(); err != nil {
		return Round{}, errs.Wrap(errs.CodeCancelled, err, "round: the caller is gone")
	}
	rooms := s.store.ListRooms(store.RoomFilter{})
	results := make([]RoomResult, len(rooms))

	var wg sync.WaitGroup
	for i, room := range rooms {
		wg.Add(1)
		go func(at int, room model.Room) {
			// The deferred call is the only place this goroutine counts itself off
			// the wait group, so the early return below leaves it to the defer too.
			defer wg.Done()

			lots := s.store.LotsIn(room.ID)
			if len(lots) == 0 {
				results[at] = passedOver(room)
				return
			}
			results[at] = s.walkRoom(ctx, room, lots)
		}(i, room)
	}
	wg.Wait()

	round := Round{Rooms: make([]RoomResult, 0, len(results))}
	for _, result := range results {
		round.Rooms = append(round.Rooms, result)
		if result.Skipped {
			round.Skipped++
			continue
		}
		round.Looked++
		round.Lots += result.Lots
		round.Sheets += result.Sheets
		if result.Code != "" {
			round.Failed++
		}
		if !result.OnTarget {
			round.OffTarget++
		}
	}
	sort.Slice(round.Rooms, func(i, j int) bool {
		return round.Rooms[i].RoomID < round.Rooms[j].RoomID
	})

	s.mu.Lock()
	s.rounds++
	s.walked += round.Looked
	s.skipped += round.Skipped
	s.mu.Unlock()
	return round, nil
}

// Totals is what the rounds have come to.
type Totals struct {
	// Rounds is how many rounds have been walked.
	Rounds int `json:"rounds"`
	// Walked is how many rooms those rounds looked at.
	Walked int `json:"walked"`
	// Skipped is how many they passed over.
	Skipped int `json:"skipped"`
}

// Sum returns what the rounds have come to.
func (s *Service) Sum() Totals {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Totals{Rounds: s.rounds, Walked: s.walked, Skipped: s.skipped}
}

// Reset clears the running totals.
func (s *Service) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rounds = 0
	s.walked = 0
	s.skipped = 0
}
