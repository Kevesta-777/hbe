package controller

import (
	"roomres/action"
	"roomres/rrcontext"
)


type ImageController struct {
	Context *rrcontext.Context

	ImageAction *action.ImageAction
}

func NewImageController(context *rrcontext.Context) *ImageController {
	return &ImageController{
		Context:   context,
		ImageAction: action.NewImageAction(context),
	}
}

func (m *ImageController) ProxyImage(originalImageUrl string ) *JsonResponse {

	return &JsonResponse{
		Body:  m.ImageAction.ProxyImage(originalImageUrl),
		Error: nil,
	}
}
