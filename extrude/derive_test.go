package extrude

import (
	"encoding/json/v2"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/aaronland/go-colours/extruder"
	"github.com/aaronland/go-colours/grid"
	"github.com/aaronland/go-colours/palette"
)

func TestClosestDistance(t *testing.T) {
	ctx := t.Context()
	gr, err := grid.NewGrid(ctx, "euclidian://")
	if err != nil {
		t.Fatal(err)
	}
	plt, err := palette.NewPalette(ctx, "css3://")
	if err != nil {
		t.Fatal(err)
	}
	ex, err := extruder.NewExtruder(ctx, "marekm4://")
	if err != nil {
		t.Fatal(err)
	}

	// Only expose Grid.Closest, as a grid without distance support would.
	legacy := struct{ grid.Grid }{gr}

	// All of these colours snap to black, including an exact match.
	for _, test := range []struct {
		grid   grid.Grid
		source color.RGBA
		want   any
	}{
		{gr, color.RGBA{A: 255}, 0.0},
		{gr, color.RGBA{R: 3, G: 4, A: 255}, 5.0},
		{gr, color.RGBA{R: 1, G: 2, B: 3, A: 255}, math.Sqrt(14)},
		{legacy, color.RGBA{A: 255}, nil},
	} {
		opts := &DeriveExtrusionsOptions{
			Grid:      test.grid,
			Palettes:  []palette.Palette{plt},
			Extruders: []extruder.Extruder{ex},
		}
		im := image.NewRGBA(image.Rect(0, 0, 1, 1))
		im.SetRGBA(0, 0, test.source)
		results, err := DeriveExtrusions(ctx, opts, im)
		if err != nil {
			t.Fatal(err)
		}
		match := results[0].Swatches[0].Closest[0]
		if got := match.Colour.Hex(); got != "#000000" {
			t.Fatalf("expected black, got %s", got)
		}
		data, err := json.Marshal(match)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		if got, ok := fields["distance"]; got != test.want || ok != (test.want != nil) {
			t.Errorf("expected distance %v for %v, got %s", test.want, test.source, data)
		}
	}
}
