package errs_test

import (
	"errors"
	"strings"
	"testing"

	"cuiqing/internal/errs"
)

func TestCodesAreKnown(t *testing.T) {
	codes := errs.Codes()
	if len(codes) != 19 {
		t.Fatalf("%d code(s), want 19", len(codes))
	}
	seen := map[errs.Code]bool{}
	for _, code := range codes {
		if seen[code] {
			t.Errorf("the code %q is listed twice", code)
		}
		seen[code] = true
		if !errs.Known(code) {
			t.Errorf("the code %q is listed but not known", code)
		}
		if errs.Sentinel(code) == nil {
			t.Errorf("the code %q has no sentinel", code)
		}
	}
	for _, code := range []errs.Code{"", "NOPE", "lot_not_found"} {
		if errs.Known(code) {
			t.Errorf("the code %q counts as known", code)
		}
		if errs.Sentinel(code) != nil {
			t.Errorf("the code %q has a sentinel", code)
		}
	}
}

func TestNewCarriesItsCodeAndDetail(t *testing.T) {
	err := errs.New(errs.CodeLotNotFound, "lot %s is not on the books", "CQ-0001")
	if err.Code != errs.CodeLotNotFound {
		t.Errorf("the code is %q", err.Code)
	}
	if err.Detail != "lot CQ-0001 is not on the books" {
		t.Errorf("the detail is %q", err.Detail)
	}
	if got := err.Error(); got != "LOT_NOT_FOUND: lot CQ-0001 is not on the books" {
		t.Errorf("the failure renders as %q", got)
	}
	if err.Unwrap() != nil {
		t.Errorf("a failure without a cause has something under it")
	}
	if !errors.Is(err, errs.LotNotFound) {
		t.Errorf("the failure does not count as a missing lot")
	}
	if errors.Is(err, errs.RoomNotFound) {
		t.Errorf("the failure counts as a missing room")
	}
}

func TestWrapKeepsTheCause(t *testing.T) {
	inner := errs.New(errs.CodeSensorBusy, "the sensor of room %s is busy", "CQ-C1")
	outer := errs.Wrap(errs.CodeShedBusy, inner, "read room %s", "CQ-C1")

	if !errors.Is(outer, errs.ShedBusy) {
		t.Errorf("the wrapper does not count as a busy shed")
	}
	if !errors.Is(outer, errs.SensorBusy) {
		t.Errorf("the wrapper does not count as a busy sensor")
	}
	if errors.Unwrap(outer) != inner {
		t.Errorf("the cause under the wrapper is %v", errors.Unwrap(outer))
	}
	if got := errs.CodeOf(outer); got != errs.CodeShedBusy {
		t.Errorf("CodeOf is %q, want %q", got, errs.CodeShedBusy)
	}
	if got := errs.Deepest(outer); got != errs.CodeSensorBusy {
		t.Errorf("Deepest is %q, want %q", got, errs.CodeSensorBusy)
	}
	if got := errs.DetailOf(outer); got != "read room CQ-C1" {
		t.Errorf("DetailOf is %q", got)
	}
	if !strings.Contains(outer.Error(), "SENSOR_BUSY") {
		t.Errorf("the wrapper renders as %q without naming its cause", outer.Error())
	}
}

func TestWrapOfThreeLayers(t *testing.T) {
	deepest := errs.New(errs.CodeTempOutOfBand, "reads 6.8℃")
	middle := errs.Wrap(errs.CodeRoomWrongUse, deepest, "room CQ-C2")
	outer := errs.Wrap(errs.CodeShedBusy, middle, "round")

	for _, want := range []*errs.Coded{errs.TempOutOfBand, errs.RoomWrongUse, errs.ShedBusy} {
		if !errors.Is(outer, want) {
			t.Errorf("the chain does not count as %v", want)
		}
	}
	if got := errs.Deepest(outer); got != errs.CodeTempOutOfBand {
		t.Errorf("Deepest is %q", got)
	}
	var coded *errs.Coded
	if !errors.As(outer, &coded) || coded.Code != errs.CodeShedBusy {
		t.Errorf("As reached %v", coded)
	}
}

func TestClassifiers(t *testing.T) {
	cases := []struct {
		err       error
		notFound  bool
		retryable bool
		outOfBand bool
	}{
		{errs.New(errs.CodeLotNotFound, "x"), true, false, false},
		{errs.New(errs.CodeRoomNotFound, "x"), true, false, false},
		{errs.New(errs.CodeSensorBusy, "x"), false, true, false},
		{errs.New(errs.CodeShedBusy, "x"), false, true, false},
		{errs.New(errs.CodeTempOutOfBand, "x"), false, false, true},
		{errs.New(errs.CodeHumidityOutOfBand, "x"), false, false, true},
		{errs.New(errs.CodeChillWarm, "x"), false, false, true},
		{errs.New(errs.CodeBadRequest, "x"), false, false, false},
		{nil, false, false, false},
	}
	for _, tc := range cases {
		if got := errs.NotFound(tc.err); got != tc.notFound {
			t.Errorf("NotFound(%v) = %v", tc.err, got)
		}
		if got := errs.Retryable(tc.err); got != tc.retryable {
			t.Errorf("Retryable(%v) = %v", tc.err, got)
		}
		if got := errs.OutOfBand(tc.err); got != tc.outOfBand {
			t.Errorf("OutOfBand(%v) = %v", tc.err, got)
		}
	}
}

func TestClassifiersWalkTheChain(t *testing.T) {
	wrapped := errs.Wrap(errs.CodeShedBusy,
		errs.New(errs.CodeLotNotFound, "lot CQ-9999"), "round")
	if !errs.NotFound(wrapped) {
		t.Errorf("a wrapped missing lot does not count as missing")
	}
	if !errs.Retryable(wrapped) {
		t.Errorf("a wrapped busy shed does not count as retryable")
	}
}

func TestCodeOfAndDetailOfOnPlainFailures(t *testing.T) {
	plain := errors.New("something else")
	if got := errs.CodeOf(plain); got != "" {
		t.Errorf("CodeOf a plain failure is %q", got)
	}
	if got := errs.DetailOf(plain); got != "" {
		t.Errorf("DetailOf a plain failure is %q", got)
	}
	if got := errs.Deepest(plain); got != "" {
		t.Errorf("Deepest a plain failure is %q", got)
	}
	if got := errs.CodeOf(nil); got != "" {
		t.Errorf("CodeOf nil is %q", got)
	}
	if got := errs.Deepest(nil); got != "" {
		t.Errorf("Deepest nil is %q", got)
	}
}

func TestCodedOnANilReceiver(t *testing.T) {
	var coded *errs.Coded
	if got := coded.Error(); got != "<nil>" {
		t.Errorf("a nil failure renders as %q", got)
	}
	if coded.Unwrap() != nil {
		t.Errorf("a nil failure has something under it")
	}
	if coded.Is(errs.LotNotFound) {
		t.Errorf("a nil failure counts as a missing lot")
	}
}

func TestCodedIsRefusesOtherTypes(t *testing.T) {
	err := errs.New(errs.CodeLotBusy, "busy")
	if err.Is(errors.New("LOT_BUSY")) {
		t.Errorf("a plain failure with the same text counts as the same failure")
	}
	if errors.Is(err, errors.New("LOT_BUSY")) {
		t.Errorf("errors.Is matched a plain failure")
	}
}

func TestSentinelsRenderWithoutADetail(t *testing.T) {
	if got := errs.LotNotFound.Error(); got != "LOT_NOT_FOUND" {
		t.Errorf("the sentinel renders as %q", got)
	}
	if got := errs.Sentinel(errs.CodeRoomFull); got != errs.RoomFull {
		t.Errorf("Sentinel handed back %v", got)
	}
}
