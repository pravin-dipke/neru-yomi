//go:build darwin && yomiocr

package vision

// This build reads screen text with yomi (github.com/y3owk1n/yomi) instead of
// Apple Vision. yomi is pure Go with its weights embedded, so there is no
// model to compile, no child process for accurate reads, and one recognizer
// for every script.
//
// What still runs through Vision in this build: DetectElements, so the
// "vision" hints strategy keeps Vision's rectangle detection for controls
// that carry no text. Text reads (ReadLines, ReadText, vim mode, copy_text,
// hint search) come from yomi.
//
// Build: CGO_ENABLED=1 go build -tags yomiocr -o bin/neru ./cmd/neru

/*
#include "../platform/darwin/vision.h"
*/
import "C"

import (
	"context"
	"image"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/y3owk1n/yomi"
	"github.com/y3owk1n/yomi/models/caucasian"
	"github.com/y3owk1n/yomi/models/cjk"
	"github.com/y3owk1n/yomi/models/indic"
	"github.com/y3owk1n/yomi/models/router"
	"github.com/y3owk1n/yomi/models/rtl"
	"github.com/y3owk1n/yomi/models/sea"
	"github.com/y3owk1n/yomi/models/western"

	"github.com/y3owk1n/neru/internal/derrors"
	"github.com/y3owk1n/neru/internal/ports"
)

func init() {
	recognizeFrame = recognizeFrameYomi
	readTextFromCapture = readTextFromCaptureYomi
	// One recognizer reads every line, so an accurate read returns the same
	// text as a fast one and callers can keep the fast read.
	accurateReadDiffers = false
	// yomi compiles nothing, so accurate reads run in the daemon.
	usesLinesHelper = false
	// Capture reads at 3x, not Retina's 2x. yomi drops a lone character under
	// 0.5 confidence, and a "}" on a line of its own sits right on that floor
	// at 2x. The extra pixels read the lone glyph, and vim mode reads once per
	// activation, not per keystroke, so the cost is not felt.
	// NERU_YOMI_SCALE overrides the resolution without a rebuild.
	readLinesScale = yomiReadLinesScale

	if value, err := strconv.ParseFloat(os.Getenv("NERU_YOMI_SCALE"), 64); err == nil && value > 0 {
		readLinesScale = int(value)
	}
}

// yomiReadLinesScale is the capture resolution for yomi reads.
const yomiReadLinesScale = 3

// yomiEngine builds the engine once. Every model loads from weights embedded
// in the binary, so the only error is a corrupt build.
var yomiEngine = sync.OnceValues(func() (*yomi.Engine, error) {
	base, err := western.Model()
	if err != nil {
		return nil, err
	}

	opts := make([]yomi.Option, 0, 5)

	for _, load := range []func() (*yomi.Model, error){
		cjk.Model,
		rtl.Model,
		indic.Model,
		sea.Model,
		caucasian.Model,
	} {
		model, err := load()
		if err != nil {
			return nil, err
		}

		opts = append(opts, yomi.WithModel(model))
	}

	routed, err := router.Model()
	if err != nil {
		return nil, err
	}

	return yomi.New(base, append(opts, yomi.WithRouter(routed))...), nil
})

// recognizeFrameYomi reads a capture with yomi. yomi's boxes are logical
// pixels from the frame's top-left, so the capture's origin is added to make
// them global.
func recognizeFrameYomi(
	ctx context.Context,
	frame readFrame,
	_ ports.TextLevel,
) ([][]ports.TextPiece, error) {
	img, err := cgImageToRGBA(frame.image)
	if err != nil {
		return nil, err
	}

	origin := image.Pt(int(frame.bounds.origin.x), int(frame.bounds.origin.y))
	width := int(frame.bounds.size.width)
	if width <= 0 {
		width = img.Rect.Dx()
	}

	scale := float64(img.Rect.Dx()) / float64(width)

	return readWithYomi(ctx, img, scale, origin)
}

// readTextFromCaptureYomi captures region at readTextScale, the resolution
// Vision's fixtures read best, and reads it with yomi.
func readTextFromCaptureYomi(
	ctx context.Context,
	region image.Rectangle,
	timeout C.int64_t,
) (string, error) {
	var captured C.CGRect

	cgImage := C.NeruCaptureRectAtScale(cRect(region), C.double(readTextScale), &captured, timeout)
	if uintptr(cgImage) == 0 {
		return "", derrors.New(derrors.CodeActionFailed, "failed to capture the region to read")
	}
	defer C.CGImageRelease(cgImage)

	img, err := cgImageToRGBA(cgImage)
	if err != nil {
		return "", err
	}

	origin := image.Pt(int(captured.origin.x), int(captured.origin.y))

	lines, err := readWithYomi(ctx, img, readTextScale, origin)
	if err != nil {
		return "", err
	}

	return joinPieces(lines), nil
}

// readWithYomi reads img and returns the pieces in global coordinates.
func readWithYomi(
	ctx context.Context,
	img *image.RGBA,
	scale float64,
	origin image.Point,
) ([][]ports.TextPiece, error) {
	engine, err := yomiEngine()
	if err != nil {
		return nil, derrors.Wrap(err, derrors.CodeInternal, "loading the OCR model")
	}

	lines, err := engine.Read(ctx, img, scale)
	if err != nil {
		return nil, derrors.Wrap(ctx.Err(), derrors.CodeContextCanceled, "text recognition was canceled")
	}

	pieces := make([][]ports.TextPiece, 0, len(lines))

	for _, line := range lines {
		words := make([]ports.TextPiece, 0, len(line.Words))

		for index, word := range line.Words {
			words = append(words, ports.TextPiece{
				Text:   word.Text,
				Bounds: word.Box.Add(origin),
				Word:   index,
			})
		}

		if len(words) > 0 {
			pieces = append(pieces, words)
		}
	}

	return pieces, nil
}

// joinPieces joins a line's words with spaces and lines with newlines.
func joinPieces(lines [][]ports.TextPiece) string {
	joined := make([]string, 0, len(lines))

	for _, line := range lines {
		words := make([]string, 0, len(line))
		for _, piece := range line {
			words = append(words, piece.Text)
		}

		joined = append(joined, strings.Join(words, " "))
	}

	return strings.Join(joined, "\n")
}
