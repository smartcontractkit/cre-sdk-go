package workflowscheduler_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	caperrors "github.com/smartcontractkit/cre-sdk-go/capabilities/errors"
	"github.com/smartcontractkit/cre-sdk-go/capabilities/scheduler/workflowscheduler"
)

// wireError builds the error a workflow sees after the host serializes a capability error.
func wireError(code caperrors.ErrorCode, msg string) error {
	serialized := fmt.Sprintf("%s:%s:%s:%s", caperrors.VisibilityPublic, caperrors.OriginUser, code, msg)
	return caperrors.DeserializeErrorFromString(serialized)
}

func TestAsRejection(t *testing.T) {
	cases := []struct {
		msg  string
		code caperrors.ErrorCode
		kind workflowscheduler.Kind
		name string
	}{
		{"schedule.callback.not_registered: callback nope", caperrors.InvalidArgument, workflowscheduler.KindCallbackNotRegistered, "CALLBACK_NOT_REGISTERED"},
		{"schedule.request.invalid: interval must be at least 1m0s", caperrors.InvalidArgument, workflowscheduler.KindRequestInvalid, "REQUEST_INVALID"},
		{"schedule.request.timeout_range: timeout too long", caperrors.InvalidArgument, workflowscheduler.KindTimeoutRange, "TIMEOUT_RANGE"},
		{"schedule.request.delay_range: start is too far ahead", caperrors.InvalidArgument, workflowscheduler.KindDelayRange, "DELAY_RANGE"},
		{"schedule.request.payload_size: params are 20000 bytes", caperrors.InvalidArgument, workflowscheduler.KindPayloadSize, "PAYLOAD_SIZE"},
		{"schedule.limit.reached: limit=1000 active=1000", caperrors.ResourceExhausted, workflowscheduler.KindLimitReached, "LIMIT_REACHED"},
		{"schedule.invalid_state: schedule is SUCCESS", caperrors.FailedPrecondition, workflowscheduler.KindInvalidState, "INVALID_STATE"},
		{"schedule.not_found: schedule abc", caperrors.NotFound, workflowscheduler.KindNotFound, "NOT_FOUND"},
		{"schedule.internal", caperrors.Internal, workflowscheduler.KindInternal, "INTERNAL"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := wireError(tc.code, tc.msg)
			rejection, ok := workflowscheduler.AsRejection(err)
			require.True(t, ok, err.Error())
			assert.Equal(t, tc.kind, rejection.Kind())
			assert.Equal(t, tc.name, rejection.Kind().String())
			assert.Equal(t, err.Error(), rejection.Error())

			var capErr caperrors.Error
			require.ErrorAs(t, rejection, &capErr)
			assert.Equal(t, tc.code, capErr.Code())

			wrapped := fmt.Errorf("calling the scheduler: %w", err)
			again, ok := workflowscheduler.AsRejection(wrapped)
			require.True(t, ok)
			assert.Equal(t, tc.kind, again.Kind())
		})
	}
}

func TestAsRejection_NotARejection(t *testing.T) {
	for _, err := range []error{
		nil,
		errors.New("boom"),
		wireError(caperrors.Internal, "something else failed"),
		errors.New("schedule.request.invalidity is not a detail"),
	} {
		_, ok := workflowscheduler.AsRejection(err)
		assert.False(t, ok, "%v", err)
	}
}

func TestKind_Detail(t *testing.T) {
	assert.Equal(t, "schedule.invalid_state", workflowscheduler.KindInvalidState.Detail())
	assert.Equal(t, "", workflowscheduler.KindUnknown.Detail())
	assert.Equal(t, "UNKNOWN", workflowscheduler.KindUnknown.String())
}
