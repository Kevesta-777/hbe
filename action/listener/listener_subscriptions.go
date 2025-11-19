package listener

import (
	"roomres/events"
	"roomres/rrcontext"
)

var Subscriptions = map[events.EventType][]func(context *rrcontext.Context) IListener{

	events.AgentRequestedCancellationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentCancellationConfirmationEmailListener(context)
		},
	},

	events.BookingConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentBookingConfirmationEmailListener(context)
		},
		func(context *rrcontext.Context) IListener {
			return NewAdminBookingConfirmationEmailListener(context)
		},
	},

	events.BookingFailedEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAdminBookingFailedEmailListener(context)
		},
	},

	events.BookingHoldConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentBookingHoldConfirmationEmailListener(context)
		},
	},

	events.ItineraryFailedEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewItineraryFailureEmailListener(context)
		},
	},

	events.TransferBookingConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewTransferBookingConfirmationEmailListener(context)
		},
	},

	events.TransferBookingHoldConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewTransferBookingHoldConfirmationEmailListener(context)
		},
	},

	events.TransferBookingCancellationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewTransferBookingCancellationEmailListener(context)
		},
	},

	events.BookingDeferConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentBookingDeferConfirmationEmailListener(context)
		},
		func(context *rrcontext.Context) IListener {
			return NewAdminBookingDeferConfirmationEmailListener(context)
		},
	},

	events.TransferBookingDeferConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentTransferBookingDeferConfirmationListener(context)
		},
		func(context *rrcontext.Context) IListener {
			return NewAdminTransferBookingDeferConfirmationListener(context)
		},
	},

	events.AttractionBookingConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAttractionBookingConfirmationEmailListener(context)
		},
		func(context *rrcontext.Context) IListener {
			return NewAdminAttractionBookingConfirmationEmailListener(context)
		},
	},

	events.AttractionBookingHoldConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentAttractionBookingHoldConfirmationEmailListener(context)
		},
	},

	events.AttractionBookingDeferConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentAttractionBookingDeferConfirmationListener(context)
		},
		func(context *rrcontext.Context) IListener {
			return NewAdminAttractionBookingDeferConfirmationListener(context)
		},
	},

	events.CarRentalBookingConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewCarRentalBookingConfirmationEmailListener(context)
		},
		func(context *rrcontext.Context) IListener {
			return NewAdminCarRentalBookingConfirmationEmailListener(context)
		},
	},

	events.CarRentalBookingHoldConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentCarRentalBookingHoldConfirmationEmailListener(context)
		},
	},

	events.CarRentalBookingDeferConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentCarRentalBookingDeferConfirmationListener(context)
		},
		func(context *rrcontext.Context) IListener {
			return NewAdminCarRentalBookingDeferConfirmationListener(context)
		},
	},

	events.MultiTourBookingConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewMultiTourBookingConfirmationEmailListener(context)
		},
		func(context *rrcontext.Context) IListener {
			return NewAdminMultiTourBookingConfirmationEmailListener(context)
		},
	},

	events.MultiTourBookingDepositConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewMultiTourBookingDepositConfirmationEmailListener(context)
		},
		// func(context *rrcontext.Context) IListener {
		// 	return NewAdminMultiTourBookingDepositConfirmationEmailListener(context)
		// },
	},

	events.MultiTourBookingHoldConfirmationEventEnum: {
		func(context *rrcontext.Context) IListener {
			return NewAgentMultiTourBookingHoldConfirmationEmailListener(context)
		},
	},

	events.MultiTourBookingDeferConfirmationEventEnum: {

		func(context *rrcontext.Context) IListener {
			return NewAgentMultiTourBookingDeferConfirmationEmailListener(context)
		},
	},
}
