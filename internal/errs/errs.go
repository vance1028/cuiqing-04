// Package errs carries the failures of the egg station in a machine readable form.
//
// Every failure the station reports is a *Coded: it carries a code the workshop and
// the API both understand, a human readable detail, and optionally the cause it grew
// out of. Callers classify a failure with errors.Is, which walks the whole chain.
package errs

import (
	"errors"
	"fmt"
)

// Code names one kind of failure.
type Code string

// The codes the station reports.
const (
	CodeLotNotFound Code = "LOT_NOT_FOUND"
	CodeLotScrapped Code = "LOT_SCRAPPED"
	CodeLotBusy     Code = "LOT_BUSY"
	CodeLotIdle     Code = "LOT_IDLE"

	CodeRoomNotFound Code = "ROOM_NOT_FOUND"
	CodeRoomWrongUse Code = "ROOM_WRONG_USE"
	CodeRoomFull     Code = "ROOM_FULL"

	CodeChillShort Code = "CHILL_SHORT"
	CodeChillLong  Code = "CHILL_LONG"
	CodeChillWarm  Code = "CHILL_WARM"

	CodeTempOutOfBand     Code = "TEMP_OUT_OF_BAND"
	CodeHumidityOutOfBand Code = "HUMIDITY_OUT_OF_BAND"
	CodeAcidMissing       Code = "ACID_MISSING"

	CodeSensorBusy Code = "SENSOR_BUSY"
	CodeSensorGone Code = "SENSOR_GONE"

	CodeNoKeeper   Code = "NO_KEEPER"
	CodeBadRequest Code = "BAD_REQUEST"
	CodeCancelled  Code = "CANCELLED"
	CodeShedBusy   Code = "SHED_BUSY"
)

// Codes returns every code the station reports, in declaration order.
func Codes() []Code {
	return []Code{
		CodeLotNotFound, CodeLotScrapped, CodeLotBusy, CodeLotIdle,
		CodeRoomNotFound, CodeRoomWrongUse, CodeRoomFull,
		CodeChillShort, CodeChillLong, CodeChillWarm,
		CodeTempOutOfBand, CodeHumidityOutOfBand, CodeAcidMissing,
		CodeSensorBusy, CodeSensorGone,
		CodeNoKeeper, CodeBadRequest, CodeCancelled, CodeShedBusy,
	}
}

// Known reports whether value names a code the station reports.
func Known(value Code) bool {
	for _, code := range Codes() {
		if code == value {
			return true
		}
	}
	return false
}

// Coded is a failure of the egg station.
type Coded struct {
	// Code says what kind of failure this is.
	Code Code
	// Detail is the human readable part of the message.
	Detail string
	// cause is the failure this one grew out of, if any.
	cause error
}

// New builds a failure without a cause.
func New(code Code, format string, args ...any) *Coded {
	return &Coded{Code: code, Detail: fmt.Sprintf(format, args...)}
}

// Wrap builds a failure that grew out of cause.
func Wrap(code Code, cause error, format string, args ...any) *Coded {
	return &Coded{Code: code, Detail: fmt.Sprintf(format, args...), cause: cause}
}

// Error renders the failure.
func (c *Coded) Error() string {
	if c == nil {
		return "<nil>"
	}
	head := string(c.Code)
	if c.Detail != "" {
		head += ": " + c.Detail
	}
	if c.cause != nil {
		return head + ": " + c.cause.Error()
	}
	return head
}

// Unwrap returns the failure this one grew out of.
func (c *Coded) Unwrap() error {
	if c == nil {
		return nil
	}
	return c.cause
}

// Is reports whether target describes the same failure as c.
func (c *Coded) Is(target error) bool {
	if c == nil {
		return false
	}
	other, ok := target.(*Coded)
	if !ok {
		return false
	}
	return c.Code == other.Code
}

// The failures callers compare against with errors.Is.
var (
	LotNotFound = &Coded{Code: CodeLotNotFound}
	LotScrapped = &Coded{Code: CodeLotScrapped}
	LotBusy     = &Coded{Code: CodeLotBusy}
	LotIdle     = &Coded{Code: CodeLotIdle}

	RoomNotFound = &Coded{Code: CodeRoomNotFound}
	RoomWrongUse = &Coded{Code: CodeRoomWrongUse}
	RoomFull     = &Coded{Code: CodeRoomFull}

	ChillShort = &Coded{Code: CodeChillShort}
	ChillLong  = &Coded{Code: CodeChillLong}
	ChillWarm  = &Coded{Code: CodeChillWarm}

	TempOutOfBand     = &Coded{Code: CodeTempOutOfBand}
	HumidityOutOfBand = &Coded{Code: CodeHumidityOutOfBand}
	AcidMissing       = &Coded{Code: CodeAcidMissing}

	SensorBusy = &Coded{Code: CodeSensorBusy}
	SensorGone = &Coded{Code: CodeSensorGone}

	NoKeeper   = &Coded{Code: CodeNoKeeper}
	BadRequest = &Coded{Code: CodeBadRequest}
	Cancelled  = &Coded{Code: CodeCancelled}
	ShedBusy   = &Coded{Code: CodeShedBusy}
)

// Sentinel returns the failure callers compare a code against, or nil when the code
// is not one the station reports.
func Sentinel(code Code) *Coded {
	for _, one := range []*Coded{
		LotNotFound, LotScrapped, LotBusy, LotIdle,
		RoomNotFound, RoomWrongUse, RoomFull,
		ChillShort, ChillLong, ChillWarm,
		TempOutOfBand, HumidityOutOfBand, AcidMissing,
		SensorBusy, SensorGone,
		NoKeeper, BadRequest, Cancelled, ShedBusy,
	} {
		if one.Code == code {
			return one
		}
	}
	return nil
}

// CodeOf returns the code of the outermost coded failure in the chain of err, or an
// empty code when there is none.
func CodeOf(err error) Code {
	var coded *Coded
	if errors.As(err, &coded) && coded != nil {
		return coded.Code
	}
	return ""
}

// DetailOf returns the detail of the outermost coded failure in the chain.
func DetailOf(err error) string {
	var coded *Coded
	if errors.As(err, &coded) && coded != nil {
		return coded.Detail
	}
	return ""
}

// Deepest returns the code of the innermost coded failure in the chain of err.
func Deepest(err error) Code {
	last := Code("")
	for err != nil {
		if coded, ok := err.(*Coded); ok && coded != nil {
			last = coded.Code
		}
		err = errors.Unwrap(err)
	}
	return last
}

// Retryable reports whether err is worth another attempt.
func Retryable(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, SensorBusy) || errors.Is(err, ShedBusy)
}

// NotFound reports whether err says that something does not exist.
func NotFound(err error) bool {
	if err == nil {
		return false
	}
	for _, missing := range []*Coded{LotNotFound, RoomNotFound} {
		if errors.Is(err, missing) {
			return true
		}
	}
	return false
}

// OutOfBand reports whether err says a measurement left its band.
func OutOfBand(err error) bool {
	if err == nil {
		return false
	}
	for _, one := range []*Coded{TempOutOfBand, HumidityOutOfBand, ChillWarm} {
		if errors.Is(err, one) {
			return true
		}
	}
	return false
}
