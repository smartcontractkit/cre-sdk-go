package workflowscheduler

import (
	"errors"
	"strings"
)

// Kind is a class of schedule rejection, stable across releases.
type Kind int

const (
	KindUnknown Kind = iota
	KindCallbackNotRegistered
	KindRequestInvalid
	KindTimeoutRange
	KindDelayRange
	KindPayloadSize
	KindLimitReached
	KindInvalidState
	KindNotFound
	KindInternal
)

// kindDetails maps each kind to the detail prefix the scheduler puts at the start of its error message.
var kindDetails = []struct {
	kind   Kind
	name   string
	detail string
}{
	{KindCallbackNotRegistered, "CALLBACK_NOT_REGISTERED", "schedule.callback.not_registered"},
	{KindRequestInvalid, "REQUEST_INVALID", "schedule.request.invalid"},
	{KindTimeoutRange, "TIMEOUT_RANGE", "schedule.request.timeout_range"},
	{KindDelayRange, "DELAY_RANGE", "schedule.request.delay_range"},
	{KindPayloadSize, "PAYLOAD_SIZE", "schedule.request.payload_size"},
	{KindLimitReached, "LIMIT_REACHED", "schedule.limit.reached"},
	{KindInvalidState, "INVALID_STATE", "schedule.invalid_state"},
	{KindNotFound, "NOT_FOUND", "schedule.not_found"},
	{KindInternal, "INTERNAL", "schedule.internal"},
}

// String returns the kind name, for example INVALID_STATE.
func (k Kind) String() string {
	for _, d := range kindDetails {
		if d.kind == k {
			return d.name
		}
	}
	return "UNKNOWN"
}

// Detail returns the detail prefix of the kind, for example schedule.invalid_state. It is empty for KindUnknown.
func (k Kind) Detail() string {
	for _, d := range kindDetails {
		if d.kind == k {
			return d.detail
		}
	}
	return ""
}

// ScheduleRejectionError is a scheduler error with its kind.
type ScheduleRejectionError struct {
	kind Kind
	err  error
}

// Kind returns the class of the rejection.
func (e *ScheduleRejectionError) Kind() Kind {
	return e.kind
}

func (e *ScheduleRejectionError) Error() string {
	return e.err.Error()
}

// Unwrap returns the error the scheduler returned.
func (e *ScheduleRejectionError) Unwrap() error {
	return e.err
}

// AsRejection returns the rejection in err, if err came from the scheduler with a known detail prefix.
func AsRejection(err error) (*ScheduleRejectionError, bool) {
	if err == nil {
		return nil, false
	}
	var rejection *ScheduleRejectionError
	if errors.As(err, &rejection) {
		return rejection, true
	}

	msg := err.Error()
	best := KindUnknown
	bestLen := 0
	for _, d := range kindDetails {
		if len(d.detail) > bestLen && hasDetail(msg, d.detail) {
			best, bestLen = d.kind, len(d.detail)
		}
	}
	if best == KindUnknown {
		return nil, false
	}
	return &ScheduleRejectionError{kind: best, err: err}, true
}

// hasDetail reports whether detail appears in msg as a whole word, followed by a colon or the end of msg.
func hasDetail(msg, detail string) bool {
	for i := 0; ; {
		j := strings.Index(msg[i:], detail)
		if j < 0 {
			return false
		}
		end := i + j + len(detail)
		if end == len(msg) || msg[end] == ':' {
			return true
		}
		i = end
	}
}
