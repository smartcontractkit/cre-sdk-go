package workflowscheduled_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/smartcontractkit/cre-sdk-go/capabilities/scheduler/workflowscheduled"
	"github.com/smartcontractkit/cre-sdk-go/cre"
)

func TestTrigger_HandlerRegistration(t *testing.T) {
	handler := cre.Handler(
		workflowscheduled.Trigger(&workflowscheduled.TriggerConfig{Callback: "tick"}),
		func(config struct{}, runtime cre.Runtime, payload *workflowscheduled.ScheduledExecutionContext) (struct{}, error) {
			return struct{}{}, nil
		},
	)

	assert.Equal(t, "workflow-scheduled-trigger@1.0.0", handler.CapabilityID())
	assert.Equal(t, "Trigger", handler.Method())

	cfg := &workflowscheduled.TriggerConfig{}
	require.NoError(t, handler.TriggerCfg().UnmarshalTo(cfg))
	assert.Equal(t, "tick", cfg.Callback)

	trigger := workflowscheduled.Trigger(&workflowscheduled.TriggerConfig{Callback: "tick"})
	payload := &workflowscheduled.ScheduledExecutionContext{
		ScheduleId:  "any-schedule-id",
		Status:      workflowscheduled.ScheduledFireStatus_SCHEDULED_FIRE_STATUS_FIRED,
		TriggerType: workflowscheduled.TriggerType_TRIGGER_TYPE_CRON,
		FireNumber:  1,
	}
	adapted, err := trigger.Adapt(payload)
	require.NoError(t, err)
	assert.True(t, proto.Equal(payload, adapted))
}
