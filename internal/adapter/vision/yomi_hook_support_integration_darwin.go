//go:build integration && darwin && yomiocr

package vision

/*
#include "../platform/darwin/vision.h"
*/
import "C"

import (
	"context"
	"image"

	"github.com/y3owk1n/neru/internal/ports"
)

// readFramesFromImage reads img through readFrameLines as a capture at origin
// would be read, for tests. PixelsPerPoint is the capture's scale.
func readFramesFromImage(
	ctx context.Context,
	img *image.RGBA,
	origin image.Point,
	pixelsPerPoint int,
) ([][]ports.TextPiece, error) {
	var (
		lines [][]ports.TextPiece
		err   error
	)

	withCGImage(img, func(cgImage C.CGImageRef, _ C.CGColorSpaceRef) {
		frame := &cgFrame{
			image: cgImage,
			bounds: C.CGRectMake(
				C.double(origin.X),
				C.double(origin.Y),
				C.double(img.Rect.Dx()/pixelsPerPoint),
				C.double(img.Rect.Dy()/pixelsPerPoint),
			),
		}

		retainFrame(frame)

		defer releaseFrame(frame)

		lines, err = readFrameLines(ctx, frame, ports.TextFast)
	})

	return lines, err
}
