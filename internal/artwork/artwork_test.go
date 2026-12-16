// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package artwork

import (
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/host"
)

// Independently decode the committed PNG with the Go standard library.
// An intentional change to the SVG requires a review of this pixel baseline.
func TestCommittedPixels(t *testing.T) {
	f, err := os.Open("../../assets/gigagopher/gigagopher.png")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := f.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	config, err := png.DecodeConfig(f)
	if err != nil || config.Width != 2048 || config.Height != 2048 {
		t.Fatalf("unexpected PNG header %+v: %v", config, err)
	}
	if _, err = f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	img, ok := decoded.(*image.NRGBA)
	if !ok || img.Stride != 2048*4 || len(img.Pix) != 2048*2048*4 {
		t.Fatalf("expected straight RGBA, got %T", decoded)
	}
	if got := host.Sum(img.Pix); got != "4515787655cb5407a53ac38da2324be018c05034f836ef94efc5509e50cf6a2b" {
		t.Fatalf("changed GigaGopher pixel digest %s", got)
	}
}
