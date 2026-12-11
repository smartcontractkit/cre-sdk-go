package workflowscheduler_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/smartcontractkit/cre-sdk-go/capabilities/scheduler/workflowscheduler"
	workflowschedulermock "github.com/smartcontractkit/cre-sdk-go/capabilities/scheduler/workflowscheduler/mock"
	"github.com/smartcontractkit/cre-sdk-go/cre/testutils"
)

func TestScheduler_Schedule(t *testing.T) {
	c, err := workflowschedulermock.NewSchedulerCapability(t)
	require.NoError(t, err)

	c.Schedule = func(_ context.Context, input *workflowscheduler.ScheduleRequest) (*workflowscheduler.ScheduleReply, error) {
		assert.Equal(t, "tick", input.GetCallback().GetCallback())
		assert.Equal(t, int64(60), input.GetCron().GetInterval().GetSeconds())
		assert.True(t, input.GetCron().GetTerminateOnSuccess())
		assert.Equal(t, "key-1", input.GetIdempotencyKey())
		return &workflowscheduler.ScheduleReply{ScheduleId: "any-schedule-id", Status: workflowscheduler.ScheduleStatus_SCHEDULE_ACCEPTED}, nil
	}

	rt := testutils.NewRuntime(t, testutils.Secrets{})

	client := &workflowscheduler.Scheduler{}
	resp, err := client.Schedule(rt, &workflowscheduler.ScheduleRequest{
		Callback: &workflowscheduler.Callback{Callback: "tick"},
		Trigger: &workflowscheduler.ScheduleRequest_Cron{Cron: &workflowscheduler.CronTriggerConfig{
			Interval:           durationpb.New(time.Minute),
			TerminateOnSuccess: true,
		}},
		IdempotencyKey: "key-1",
	}).Await()
	require.NoError(t, err)
	assert.Equal(t, "any-schedule-id", resp.ScheduleId)
	assert.Equal(t, workflowscheduler.ScheduleStatus_SCHEDULE_ACCEPTED, resp.Status)
}

func TestScheduler_Cancel(t *testing.T) {
	c, err := workflowschedulermock.NewSchedulerCapability(t)
	require.NoError(t, err)

	c.Cancel = func(_ context.Context, input *workflowscheduler.CancelRequest) (*workflowscheduler.CancelReply, error) {
		assert.Equal(t, "any-schedule-id", input.ScheduleId)
		return &workflowscheduler.CancelReply{}, nil
	}

	rt := testutils.NewRuntime(t, testutils.Secrets{})

	client := &workflowscheduler.Scheduler{}
	_, err = client.Cancel(rt, &workflowscheduler.CancelRequest{ScheduleId: "any-schedule-id"}).Await()
	require.NoError(t, err)
}

func TestScheduler_MarkSuccess(t *testing.T) {
	c, err := workflowschedulermock.NewSchedulerCapability(t)
	require.NoError(t, err)

	c.MarkSuccess = func(_ context.Context, input *workflowscheduler.MarkSuccessRequest) (*workflowscheduler.MarkSuccessReply, error) {
		assert.Equal(t, "any-schedule-id", input.ScheduleId)
		return &workflowscheduler.MarkSuccessReply{}, nil
	}

	rt := testutils.NewRuntime(t, testutils.Secrets{})

	client := &workflowscheduler.Scheduler{}
	_, err = client.MarkSuccess(rt, &workflowscheduler.MarkSuccessRequest{ScheduleId: "any-schedule-id"}).Await()
	require.NoError(t, err)
}

func TestScheduler_CapabilityError(t *testing.T) {
	c, err := workflowschedulermock.NewSchedulerCapability(t)
	require.NoError(t, err)

	c.MarkSuccess = func(_ context.Context, _ *workflowscheduler.MarkSuccessRequest) (*workflowscheduler.MarkSuccessReply, error) {
		return nil, errors.New("schedule.invalid_state: schedule is SUCCESS")
	}

	rt := testutils.NewRuntime(t, testutils.Secrets{})

	client := &workflowscheduler.Scheduler{}
	_, err = client.MarkSuccess(rt, &workflowscheduler.MarkSuccessRequest{ScheduleId: "any-schedule-id"}).Await()
	require.Error(t, err)
	rejection, ok := workflowscheduler.AsRejection(err)
	require.True(t, ok)
	assert.Equal(t, workflowscheduler.KindInvalidState, rejection.Kind())
}
