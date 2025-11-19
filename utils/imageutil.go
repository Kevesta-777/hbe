package utils

import (
	"image"

	"github.com/disintegration/gift"
)

type SubImager interface {
	SubImage(r image.Rectangle) image.Image
}

func ResizeImage(original image.Image, dX, dY int) image.Image {

	var result image.Image

	originalDx, originalDy := original.Bounds().Dx(), original.Bounds().Dy()

	ratioX, ratioY := float64(dX)/float64(originalDx), float64(dY)/float64(originalDy)

	var tmpImage image.Image

	resizeByX := false

	if ratioX < 1.0 && ratioY < 1.0 {
		resizeByX = ratioX > ratioY
	} else if ratioX > 1.0 {

		if ratioY > 1.0 {
			resizeByX = ratioY > ratioX
		} else {
			resizeByX = true
		}
	}

	if resizeByX {

		tmpImage = ResizeImageObject2(original, dX, 0)

	} else {

		tmpImage = ResizeImageObject2(original, 0, dY)
	}

	var targetRect image.Rectangle
	targetRect.Min, targetRect.Max = tmpImage.Bounds().Min, tmpImage.Bounds().Max

	currentDx, currentDy := tmpImage.Bounds().Dx(), tmpImage.Bounds().Dy()

	deltaX, deltaY := currentDx-dX, currentDy-dY

	if deltaX > 0 {

		halfDelta := int(deltaX / 2.0)

		targetRect.Min.X = tmpImage.Bounds().Min.X + halfDelta
		targetRect.Max.X = tmpImage.Bounds().Max.X - (deltaX - halfDelta)
	}

	if deltaY > 0 {

		halfDelta := int(deltaY / 2.0)

		targetRect.Min.Y = tmpImage.Bounds().Min.Y + halfDelta
		targetRect.Max.Y = tmpImage.Bounds().Max.Y - (deltaY - halfDelta)
	}

	result = tmpImage.(SubImager).SubImage(targetRect)

	return result
}

func ResizeImageObject2(original image.Image, dX, dY int) image.Image {

	filter := gift.Resize(dX, dY, gift.LanczosResampling)

	g := gift.New(filter)
	dst := image.NewNRGBA(g.Bounds(original.Bounds()))
	g.Draw(dst, original)

	return dst
}
