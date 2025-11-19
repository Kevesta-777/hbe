package controller

import (
	"roomres/action/gst"
	"roomres/model"
	"roomres/rrcontext"
)


type GstController struct {
	Context *rrcontext.Context

	GstAction *gst.GstAction
}

func NewGstController(context *rrcontext.Context) *GstController {
	return &GstController{
		Context:   context,
		GstAction: gst.NewGstAction(context),
	}
}

func (m *GstController) GenerateGstMessageByProviderAndHotel(request *model.GstRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.GstAction.GenerateGstMessageByProviderAndHotel(request),
		Error: nil,
	}

}

func (m *GstController) GenerateGstMessageByBooking(request *model.GstBookingRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.GstAction.GenerateGstMessageByBooking(request),
		Error: nil,
	}

}
