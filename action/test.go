package action

import (
	"roomres/rrcontext"
)

type TestAction struct {
	Context *rrcontext.Context

	ItineraryTickerAction *ItineraryTickerAction
}

func NewTestAction(context *rrcontext.Context) *TestAction {

	return &TestAction{
		Context: context,

		ItineraryTickerAction: NewItineraryTickerAction(context),
	}
}

func (m *TestAction) Test() {

	m.ItineraryTickerAction.ProcessHeldItineraries()

	//fmt.Printf("test %s test", "-test- \n")

	return
}
