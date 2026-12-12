//go:build integration && darwin

package vision

import (
	"context"
	"image"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/y3owk1n/yomi"
	"github.com/y3owk1n/yomi/models/caucasian"
	"github.com/y3owk1n/yomi/models/cjk"
	"github.com/y3owk1n/yomi/models/indic"
	"github.com/y3owk1n/yomi/models/router"
	"github.com/y3owk1n/yomi/models/rtl"
	"github.com/y3owk1n/yomi/models/sea"
	"github.com/y3owk1n/yomi/models/western"
)

// TestYomiAB prints what Apple Vision and yomi read off the same fixture
// pixels, and how long each takes. Vision is the reference text.
func TestYomiAB(t *testing.T) {
	cases := []struct {
		path  string
		scale int
	}{
		{filepath.Join("..", "platform", "testdata", "ocr", "1080p-11pt.png"), 1},
		{filepath.Join("..", "platform", "testdata", "ocr", "1080p-13pt.png"), 1},
		{filepath.Join("..", "platform", "testdata", "ocr", "4k-16.5pt.png"), 2},
		{filepath.Join("..", "platform", "testdata", "scripts", "cjk-16pt-2x.png"), 2},
		{filepath.Join("..", "platform", "testdata", "scripts", "mixed-line-16pt-2x.png"), 2},
	}

	engine := buildYomiEngine(t)

	for _, testCase := range cases {
		t.Run(filepath.Base(testCase.path), func(t *testing.T) {
			img := loadFixtureFrame(t, testCase.path)

			visionStart := time.Now()
			vision := readLinesFromImage(img, testCase.scale)
			visionTook := time.Since(visionStart)

			yomiStart := time.Now()

			lines, err := engine.Read(context.Background(), img, float64(testCase.scale))
			if err != nil {
				t.Fatalf("yomi read: %v", err)
			}

			yomiTook := time.Since(yomiStart)

			t.Logf("vision %v / yomi %v", visionTook, yomiTook)
			t.Logf("vision: %s", joinReadPieces(vision))
			t.Logf("yomi:   %s", joinYomiLines(lines))
		})
	}
}

func buildYomiEngine(t *testing.T) *yomi.Engine {
	t.Helper()

	base, err := western.Model()
	if err != nil {
		t.Fatal(err)
	}

	opts := make([]yomi.Option, 0, 5)

	for _, load := range []func() (*yomi.Model, error){
		cjk.Model, rtl.Model, indic.Model, sea.Model, caucasian.Model,
	} {
		model, err := load()
		if err != nil {
			t.Fatal(err)
		}

		opts = append(opts, yomi.WithModel(model))
	}

	routed, err := router.Model()
	if err != nil {
		t.Fatal(err)
	}

	return yomi.New(base, append(opts, yomi.WithRouter(routed))...)
}

func joinYomiLines(lines []yomi.Line) string {
	joined := make([]string, 0, len(lines))

	for _, line := range lines {
		words := make([]string, 0, len(line.Words))
		for _, word := range line.Words {
			words = append(words, word.Text)
		}

		joined = append(joined, strings.Join(words, " "))
	}

	return strings.Join(joined, " | ")
}

func joinReadPieces(pieces []readPiece) string {
	words := make([]string, 0, len(pieces))
	for _, piece := range pieces {
		words = append(words, piece.text)
	}

	return strings.Join(words, " ")
}

var _ image.Image = (*image.RGBA)(nil)
