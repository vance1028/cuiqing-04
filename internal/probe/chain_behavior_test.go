package probe_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/probe"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
)

// A read that failed for a reason worth another go is tried once more, so a failed
// read can carry two failures: the one the last attempt ended with and the one the
// first attempt ended with. These tests pin down which of the two callers classify
// against.

// newProbes builds a probe service on the demo data set.
func newProbes(t *testing.T) (*probe.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return probe.New(st), st
}

func TestReadChainOfARetriedReadThatThenFailed(t *testing.T) {
	probes, _ := newProbes(t)

	// The second cold store has a sensor that refuses the first attempt and a
	// temperature outside its band, so the read goes twice: the first attempt ends
	// busy, the second ends out of band. Out of band is what the read failed for.
	_, err := probes.Read(context.Background(), seed.WarmColdRoomID)
	if err == nil {
		t.Fatalf("the read of %s went through", seed.WarmColdRoomID)
	}

	var readErr *probe.ReadError
	if !errors.As(err, &readErr) {
		t.Fatalf("the failure %v is not a *ReadError", err)
	}
	if readErr.Tries != 2 {
		t.Fatalf("the read went to the sensor %d time(s), want 2", readErr.Tries)
	}
	if !errors.Is(err, errs.TempOutOfBand) {
		t.Errorf("the failure %v does not count as out of band: the read failed for "+
			"what the last attempt found, not for the busy sensor it already got past", err)
	}
	if errors.Is(err, errs.SensorBusy) {
		t.Errorf("the failure %v counts as a busy sensor, but the sensor answered on "+
			"the second attempt", err)
	}
	if got := errs.CodeOf(err); got != errs.CodeTempOutOfBand {
		t.Errorf("the code of the failure is %q, want %q", got, errs.CodeTempOutOfBand)
	}
	if got := errs.Deepest(err); got != errs.CodeTempOutOfBand {
		t.Errorf("the innermost code is %q, want %q", got, errs.CodeTempOutOfBand)
	}
	if !errs.OutOfBand(err) {
		t.Errorf("the failure %v does not count as a measurement out of its band", err)
	}
	if errs.Retryable(err) {
		t.Errorf("the failure %v says it is worth another go", err)
	}
}

func TestReadChainUnwrapsToWhatTheReadFailedFor(t *testing.T) {
	probes, _ := newProbes(t)

	_, err := probes.Read(context.Background(), seed.WarmColdRoomID)
	if err == nil {
		t.Fatalf("the read of %s went through", seed.WarmColdRoomID)
	}
	under := errors.Unwrap(err)
	if under == nil {
		t.Fatalf("the failure %v has nothing under it", err)
	}
	var coded *errs.Coded
	if !errors.As(under, &coded) {
		t.Fatalf("what is under the failure, %v, is not a coded failure", under)
	}
	if coded.Code != errs.CodeTempOutOfBand {
		t.Errorf("what is under the failure has the code %q, want %q: unwrapping has "+
			"to reach the failure the read failed for", coded.Code, errs.CodeTempOutOfBand)
	}
}

func TestReadChainKeepsTheFirstAttemptForTheLog(t *testing.T) {
	probes, _ := newProbes(t)

	_, err := probes.Read(context.Background(), seed.WarmColdRoomID)
	if err == nil {
		t.Fatalf("the read of %s went through", seed.WarmColdRoomID)
	}
	var readErr *probe.ReadError
	if !errors.As(err, &readErr) {
		t.Fatalf("the failure %v is not a *ReadError", err)
	}
	// The first attempt is still on the record, and the message shows both halves.
	if !errors.Is(readErr.First, errs.SensorBusy) {
		t.Errorf("the first attempt is recorded as %v, want a busy sensor", readErr.First)
	}
	if !errors.Is(readErr.Cause, errs.TempOutOfBand) {
		t.Errorf("the last attempt is recorded as %v, want out of band", readErr.Cause)
	}
	if !readErr.Retried() {
		t.Errorf("the read says it was not retried")
	}
	message := err.Error()
	if !strings.Contains(message, string(errs.CodeTempOutOfBand)) {
		t.Errorf("the message %q does not name what the read failed for", message)
	}
	if !strings.Contains(message, "first attempt") {
		t.Errorf("the message %q does not show the first attempt", message)
	}
}

func TestReadChainOfASingleAttemptThatFailed(t *testing.T) {
	probes, _ := newProbes(t)

	// The forcing room whose sensor is gone never answers, so the read gives up
	// after one attempt. Here the two halves are the same failure, and this is the
	// control: classification has to work on this one whatever else happens.
	_, err := probes.Read(context.Background(), seed.BlindRoomID)
	if err == nil {
		t.Fatalf("the read of %s went through", seed.BlindRoomID)
	}
	var readErr *probe.ReadError
	if !errors.As(err, &readErr) {
		t.Fatalf("the failure %v is not a *ReadError", err)
	}
	if readErr.Tries != 1 || readErr.Retried() {
		t.Errorf("the read went to the sensor %d time(s)", readErr.Tries)
	}
	if !errors.Is(err, errs.SensorGone) {
		t.Errorf("the failure %v does not count as a sensor that is gone", err)
	}
	if got := errs.CodeOf(err); got != errs.CodeSensorGone {
		t.Errorf("the code of the failure is %q, want %q", got, errs.CodeSensorGone)
	}
}

func TestReadChainOfASingleAttemptOutOfBand(t *testing.T) {
	probes, _ := newProbes(t)

	// The damp forcing room has a sensor that answers straight away and a humidity
	// outside its band, so the read fails on the first attempt. Another control.
	_, err := probes.Read(context.Background(), seed.DampRoomID)
	if err == nil {
		t.Fatalf("the read of %s went through", seed.DampRoomID)
	}
	if !errors.Is(err, errs.HumidityOutOfBand) {
		t.Errorf("the failure %v does not count as humidity out of band", err)
	}
	if got := errs.CodeOf(err); got != errs.CodeHumidityOutOfBand {
		t.Errorf("the code of the failure is %q, want %q",
			got, errs.CodeHumidityOutOfBand)
	}
	var readErr *probe.ReadError
	if errors.As(err, &readErr) && readErr.Tries != 1 {
		t.Errorf("the read went to the sensor %d time(s), want 1", readErr.Tries)
	}
}

func TestReadChainOfARetriedReadThatWentThrough(t *testing.T) {
	probes, _ := newProbes(t)

	// The first cold store has a busy sensor and a temperature inside its band, so
	// the second attempt answers and the read goes through. Nothing to classify.
	reading, err := probes.Read(context.Background(), seed.ColdRoomID)
	if err != nil {
		t.Fatalf("the read of %s: %v", seed.ColdRoomID, err)
	}
	if reading.Attempts != 2 {
		t.Errorf("the read took %d attempt(s), want 2", reading.Attempts)
	}
	if reading.TempDeci != 32 || reading.HumidityPercent != 60 {
		t.Errorf("the reading = %+v", reading)
	}
	if reading.Minute != 1 {
		t.Errorf("the reading was booked at minute %d, want 1", reading.Minute)
	}
}

func TestReadChainOfEveryRoomOfTheStation(t *testing.T) {
	probes, _ := newProbes(t)

	cases := []struct {
		roomID string
		code   errs.Code
		tries  int
	}{
		{seed.ColdRoomID, "", 2},
		{seed.WarmColdRoomID, errs.CodeTempOutOfBand, 2},
		{seed.ForceRoomID, "", 1},
		{seed.DampRoomID, errs.CodeHumidityOutOfBand, 1},
		{seed.BlindRoomID, errs.CodeSensorGone, 1},
		{seed.EmptyRoomID, "", 1},
	}
	for _, tc := range cases {
		reading, err := probes.Read(context.Background(), tc.roomID)
		if tc.code == "" {
			if err != nil {
				t.Errorf("the read of %s: %v", tc.roomID, err)
				continue
			}
			if reading.Attempts != tc.tries {
				t.Errorf("%s took %d attempt(s), want %d",
					tc.roomID, reading.Attempts, tc.tries)
			}
			continue
		}
		if err == nil {
			t.Errorf("the read of %s went through", tc.roomID)
			continue
		}
		if got := errs.CodeOf(err); got != tc.code {
			t.Errorf("%s failed with %q, want %q", tc.roomID, got, tc.code)
		}
		if got := errs.Deepest(err); got != tc.code {
			t.Errorf("%s: the innermost code is %q, want %q", tc.roomID, got, tc.code)
		}
	}
}

func TestReadChainOfARoundOfEveryRoom(t *testing.T) {
	probes, _ := newProbes(t)

	rows, err := probes.Round(context.Background())
	if err != nil {
		t.Fatalf("a round of every room: %v", err)
	}
	if len(rows) != 6 {
		t.Fatalf("%d row(s), want 6", len(rows))
	}
	want := map[string]errs.Code{
		"CQ-C1": "",
		"CQ-C2": errs.CodeTempOutOfBand,
		"CQ-F1": "",
		"CQ-F2": errs.CodeHumidityOutOfBand,
		"CQ-F3": errs.CodeSensorGone,
		"CQ-F4": "",
	}
	for _, row := range rows {
		if got, ok := want[row.RoomID]; !ok || row.Code != got {
			t.Errorf("%s came back with %q, want %q", row.RoomID, row.Code, got)
		}
	}
}

func TestReadChainAfterTheBandIsWidened(t *testing.T) {
	probes, st := newProbes(t)

	// Bring the second cold store back inside its band and the retried read goes
	// through, which shows the retry itself was never the problem.
	if err := st.SetRoomClimate(seed.WarmColdRoomID, 40, 62); err != nil {
		t.Fatalf("cool %s down: %v", seed.WarmColdRoomID, err)
	}
	reading, err := probes.Read(context.Background(), seed.WarmColdRoomID)
	if err != nil {
		t.Fatalf("the read of %s after cooling: %v", seed.WarmColdRoomID, err)
	}
	if reading.Attempts != 2 || reading.TempDeci != 40 {
		t.Errorf("the reading = %+v", reading)
	}
}

func TestReadChainOfARoomWhoseSensorWasFixed(t *testing.T) {
	probes, st := newProbes(t)

	// With the sensor answering straight away the second cold store fails on its
	// first attempt, and then the two halves are the same failure again.
	if err := st.SetSensor(seed.WarmColdRoomID, model.SensorOK); err != nil {
		t.Fatalf("fix the sensor of %s: %v", seed.WarmColdRoomID, err)
	}
	_, err := probes.Read(context.Background(), seed.WarmColdRoomID)
	if err == nil {
		t.Fatalf("the read of %s went through", seed.WarmColdRoomID)
	}
	if !errors.Is(err, errs.TempOutOfBand) {
		t.Errorf("the failure %v does not count as out of band", err)
	}
	var readErr *probe.ReadError
	if errors.As(err, &readErr) && readErr.Tries != 1 {
		t.Errorf("the read went to the sensor %d time(s), want 1", readErr.Tries)
	}
}

func TestReadChainRefusals(t *testing.T) {
	probes, _ := newProbes(t)

	if _, err := probes.Read(context.Background(), "CQ-R9"); err == nil {
		t.Error("a room that does not exist was read")
	} else if !errors.Is(err, errs.RoomNotFound) {
		t.Errorf("a room that does not exist failed with %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := probes.Read(ctx, seed.ForceRoomID); err == nil {
		t.Error("a read was taken for a caller that is gone")
	} else if !errors.Is(err, errs.Cancelled) {
		t.Errorf("a caller that is gone failed with %v", err)
	}
}

func TestReadChainOfANilReadError(t *testing.T) {
	var readErr *probe.ReadError
	if got := readErr.Error(); got != "<nil>" {
		t.Errorf("a nil read failure renders as %q", got)
	}
	if readErr.Unwrap() != nil {
		t.Errorf("a nil read failure has something under it")
	}
	if readErr.Retried() {
		t.Errorf("a nil read failure says it was retried")
	}
}
