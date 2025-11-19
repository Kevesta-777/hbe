package controller

import (
	"roomres/action"
	"roomres/rrcontext"
)

type IpResolutionController struct {
	Context            *rrcontext.Context
	IpResolutionAction *action.IpResolutionAction
}

func NewIpResolutionController(context *rrcontext.Context) *IpResolutionController {
	return &IpResolutionController{
		Context:            context,
		IpResolutionAction: action.NewIpResolutionAction(context),
	}
}

func (m *IpResolutionController) ResolveCountryByCloudFrontHeader() *JsonResponse {

	// no security

	return &JsonResponse{
		Body:  m.IpResolutionAction.ResolveCountryByCloudFrontHeader(m.Context.Request.Header),
		Error: nil,
	}
}
