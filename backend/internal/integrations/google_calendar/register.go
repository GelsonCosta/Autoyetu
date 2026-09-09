package google_calendar

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Google Calendar triggers and actions in the node registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = calendarIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers - Event Lifecycle (3)
	r.Register(GetOnEventCreatedDescriptor(icon), ExecuteOnEventCreated)
	r.Register(GetOnEventUpdatedDescriptor(icon), ExecuteOnEventUpdated)
	r.Register(GetOnEventCancelledDescriptor(icon), ExecuteOnEventCancelled)

	// Triggers - Event Timing (2)
	r.Register(GetOnEventStartedDescriptor(icon), ExecuteOnEventStarted)
	r.Register(GetOnEventEndedDescriptor(icon), ExecuteOnEventEnded)

	// Calendar Actions (1)
	r.Register(GetGetAvailabilityDescriptor(icon), ExecuteGetAvailability)

	// Event Actions (5)
	r.Register(GetCreateEventDescriptor(icon), ExecuteCreateEvent)
	r.Register(GetUpdateEventDescriptor(icon), ExecuteUpdateEvent)
	r.Register(GetDeleteEventDescriptor(icon), ExecuteDeleteEvent)
	r.Register(GetGetEventDescriptor(icon), ExecuteGetEvent)
	r.Register(GetGetManyEventsDescriptor(icon), ExecuteGetManyEvents)

	// AI Agent Tool (MCP)
	CalendarMCPDescriptor.Icon = icon
	r.Register(CalendarMCPDescriptor, ExecuteCalendarMCPTool)
}

