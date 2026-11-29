package tablecontrast

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func filled(width, height int, shade color.NRGBA) *image.NRGBA {
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for at := 0; at < len(picture.Pix); at += 4 {
		picture.Pix[at], picture.Pix[at+1], picture.Pix[at+2], picture.Pix[at+3] = shade.R, shade.G, shade.B, shade.A
	}
	return picture
}

func near(got, want float64) bool {
	return math.Abs(got-want) < 1e-9
}

func TestTheBoardIsTheCentredLandscapeRegionScaledToTheHeight(t *testing.T) {
	cases := []struct {
		bounds image.Rectangle
		want   image.Rectangle
	}{
		{image.Rect(0, 0, 1920, 1080), image.Rect(202, 280, 1718, 801)},
		{image.Rect(0, 0, 1280, 720), image.Rect(135, 186, 1146, 533)},
		{image.Rect(10, 20, 1930, 1100), image.Rect(212, 300, 1728, 821)},
		{image.Rect(0, 0, 1000, 1080), image.Rect(0, 280, 1000, 801)},
	}
	for _, c := range cases {
		if got := boardArea(c.bounds); got != c.want {
			t.Errorf("%v: board %v, want %v", c.bounds, got, c.want)
		}
	}
}

func TestAPlainTableIsMeasuredAgainstTheIvoryFace(t *testing.T) {
	black := Measure(filled(192, 108, color.NRGBA{A: 255}))
	if want := (IvoryLuminance + 0.05) / 0.05; !near(black.Median, want) || !near(black.P90, want) {
		t.Fatalf("black table %+v, want %v", black, want)
	}
	white := Measure(filled(192, 108, color.NRGBA{R: 255, G: 255, B: 255, A: 255}))
	if want := (IvoryLuminance + 0.05) / 1.05; !near(white.Median, want) || white.Meets(Thresholds{Median: 1, P90: 0}) {
		t.Fatalf("white table %+v, want %v", white, want)
	}
}

func TestOnlyTheBoardCountsAndTheBrightMotifsSetThe90thPercentile(t *testing.T) {
	picture := filled(1920, 1080, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	area := boardArea(picture.Bounds())
	dark, bright := color.NRGBA{R: 20, G: 20, B: 30, A: 255}, color.NRGBA{R: 140, G: 120, B: 60, A: 255}
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if x-area.Min.X < area.Dx()/5 {
				picture.SetNRGBA(x, y, bright)
			} else {
				picture.SetNRGBA(x, y, dark)
			}
		}
	}
	got := Measure(picture)
	median, p90 := (IvoryLuminance+0.05)/(Luminance(dark)+0.05), (IvoryLuminance+0.05)/(Luminance(bright)+0.05)
	if !near(got.Median, median) || !near(got.P90, p90) {
		t.Fatalf("measured %+v, want median %v and 90th percentile %v", got, median, p90)
	}
}

func TestThePercentileInterpolatesBetweenRanks(t *testing.T) {
	sorted := []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if got := percentile(sorted, 0.5); got != 5 {
		t.Fatalf("median %v", got)
	}
	if got := percentile([]float64{0, 10}, 0.9); !near(got, 9) {
		t.Fatalf("90th percentile %v", got)
	}
	if got := percentile([]float64{4}, 0.9); got != 4 {
		t.Fatalf("single value %v", got)
	}
}

func TestATableMeetsTheMinimumOnlyWhenBothRatiosReachIt(t *testing.T) {
	minimum := Thresholds{Median: 7, P90: 4.5}
	cases := map[Ratios]bool{
		{Median: 7, P90: 4.5}:     true,
		{Median: 9.2, P90: 8.3}:   true,
		{Median: 6.98, P90: 5.2}:  false,
		{Median: 10.9, P90: 4.46}: false,
	}
	for ratios, want := range cases {
		if got := ratios.Meets(minimum); got != want {
			t.Errorf("%+v meets %+v: %v, want %v", ratios, minimum, got, want)
		}
	}
}

func TestANonPlainPictureIsMeasuredLikeItsPlainCopy(t *testing.T) {
	plain := filled(192, 108, color.NRGBA{R: 40, G: 30, B: 90, A: 255})
	wide := image.NewNRGBA64(plain.Bounds())
	for y := 0; y < 108; y++ {
		for x := 0; x < 192; x++ {
			wide.Set(x, y, plain.At(x, y))
		}
	}
	if Measure(wide) != Measure(plain) {
		t.Fatalf("16 bit %+v, 8 bit %+v", Measure(wide), Measure(plain))
	}
}
