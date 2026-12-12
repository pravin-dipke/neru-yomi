//go:build integration && darwin && yomiocr

package vision

import (
	"context"
	"image"
	"path/filepath"
	"strings"
	"testing"
)

// TestReadFrameLines_Yomi reads a fixture through the hook the yomiocr tag
// installs, so the CGImage to RGBA conversion, the scale and the global offset
// are all covered.
func TestReadFrameLines_Yomi(t *testing.T) {
	img := loadFixtureFrame(
		t,
		filepath.Join("..", "platform", "testdata", "scripts", "cjk-16pt-2x.png"),
	)

	origin := image.Pt(100, 50)

	lines, err := readFramesFromImage(context.Background(), img, origin, 2)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	if len(lines) != 3 {
		t.Fatalf("read %d lines, want 3", len(lines))
	}

	if !strings.Contains(joinPieces(lines), "今天") {
		t.Fatalf("read %q, want it to contain 今天", joinPieces(lines))
	}

	first := lines[0][0].Bounds
	if first.Min.X < origin.X || first.Min.Y < origin.Y {
		t.Fatalf("first word at %v, want boxes offset by %v", first, origin)
	}
}
