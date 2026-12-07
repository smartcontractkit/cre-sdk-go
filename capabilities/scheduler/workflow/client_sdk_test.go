package workflow_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/smartcontractkit/cre-sdk-go/capabilities/scheduler/workflow"
	workflowmock "github.com/smartcontractkit/cre-sdk-go/capabilities/scheduler/workflow/mock"
	"github.com/smartcontractkit/cre-sdk-go/cre"
	"github.com/smartcontractkit/cre-sdk-go/cre/testutils"
)

func TestScheduler_Schedule(t *testing.T) {
	c, err := workflowmock.NewSchedulerCapability(t)
	require.NoError(t, err)

	c.Schedule = func(_ context.Context, input *workflow.ScheduleRequest) (*workflow.ScheduleResponse, error) {
		assert.Equal(t, "tick", input.Target)
		return &workflow.ScheduleResponse{ScheduleId: "any-schedule-id"}, nil
	}

	rt := testutils.NewRuntime(t, testutils.Secrets{})

	client := &workflow.Scheduler{}
	resp, err := client.Schedule(rt, &workflow.ScheduleRequest{
		Target:    "tick",
		StartTime: timestamppb.Now(),
	}).Await()
	require.NoError(t, err)
	assert.Equal(t, "any-schedule-id", resp.ScheduleId)
}

func TestScheduler_Cancel(t *testing.T) {
	c, err := workflowmock.NewSchedulerCapability(t)
	require.NoError(t, err)

	c.Cancel = func(_ context.Context, input *workflow.CancelRequest) (*workflow.CancelResponse, error) {
		assert.Equal(t, "any-schedule-id", input.ScheduleId)
		return &workflow.CancelResponse{Found: true}, nil
	}

	rt := testutils.NewRuntime(t, testutils.Secrets{})

	client := &workflow.Scheduler{}
	resp, err := client.Cancel(rt, &workflow.CancelRequest{ScheduleId: "any-schedule-id"}).Await()
	require.NoError(t, err)
	assert.True(t, resp.Found)
}

func TestScheduler_Complete(t *testing.T) {
	c, err := workflowmock.NewSchedulerCapability(t)
	require.NoError(t, err)

	c.Complete = func(_ context.Context, input *workflow.CompleteRequest) (*workflow.CompleteResponse, error) {
		assert.Equal(t, "any-schedule-id", input.ScheduleId)
		return &workflow.CompleteResponse{Found: true}, nil
	}

	rt := testutils.NewRuntime(t, testutils.Secrets{})

	client := &workflow.Scheduler{}
	resp, err := client.Complete(rt, &workflow.CompleteRequest{ScheduleId: "any-schedule-id"}).Await()
	require.NoError(t, err)
	assert.True(t, resp.Found)
}

func TestOnSchedule_HandlerRegistration(t *testing.T) {
	handler := cre.Handler(
		workflow.OnSchedule(&workflow.Config{Target: "tick"}),
		func(config struct{}, runtime cre.Runtime, payload *workflow.Payload) (struct{}, error) {
			return struct{}{}, nil
		},
	)

	assert.Equal(t, "workflow-scheduler@1.0.0", handler.CapabilityID())
	assert.Equal(t, "OnSchedule", handler.Method())

	cfg := &workflow.Config{}
	require.NoError(t, handler.TriggerCfg().UnmarshalTo(cfg))
	assert.Equal(t, "tick", cfg.Target)

	trigger := workflow.OnSchedule(&workflow.Config{Target: "tick"})
	payload := &workflow.Payload{ScheduleId: "any-schedule-id", FireNumber: 1}
	adapted, err := trigger.Adapt(payload)
	require.NoError(t, err)
	assert.True(t, proto.Equal(payload, adapted))
}
