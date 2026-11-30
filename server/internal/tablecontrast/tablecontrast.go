package tablecontrast

import (
	"image"
	"image/color"
	"math"
	"slices"
)

const (
	BoardWidth     = 1516
	BoardHeight    = 521
	BoardUnits     = 1080
	IvoryLuminance = 0.743
)

type Ratios struct {
	Median float64 `json:"median"`
	P90    float64 `json:"p90"`
}

type Thresholds struct {
	Median float64 `json:"median"`
	P90    float64 `json:"p90"`
}

func (r Ratios) Meets(minimum Thresholds) bool {
	return r.Median >= minimum.Median && r.P90 >= minimum.P90
}

var linear = func() [256]float64 {
	var table [256]float64
	for level := range table {
		channel := float64(level) / 255
		if channel <= 0.04045 {
			table[level] = channel / 12.92
		} else {
			table[level] = math.Pow((channel+0.055)/1.055, 2.4)
		}
	}
	return table
}()

func Measure(picture image.Image) Ratios {
	levels := boardLuminance(picture)
	if len(levels) == 0 {
		return Ratios{}
	}
	slices.Sort(levels)
	return Ratios{Median: againstIvory(percentile(levels, 0.5)), P90: againstIvory(percentile(levels, 0.9))}
}

func Luminance(rgb color.NRGBA) float64 {
	return 0.2126*linear[rgb.R] + 0.7152*linear[rgb.G] + 0.0722*linear[rgb.B]
}

func againstIvory(background float64) float64 {
	return (IvoryLuminance + 0.05) / (background + 0.05)
}

func percentile(sorted []float64, rank float64) float64 {
	position := rank * float64(len(sorted)-1)
	low := int(math.Floor(position))
	high := min(low+1, len(sorted)-1)
	return sorted[low] + (sorted[high]-sorted[low])*(position-float64(low))
}

func boardLuminance(picture image.Image) []float64 {
	area := boardArea(picture.Bounds())
	levels := make([]float64, 0, area.Dx()*area.Dy())
	plain, isPlain := picture.(*image.NRGBA)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if isPlain {
				at := plain.PixOffset(x, y)
				levels = append(levels, Luminance(color.NRGBA{R: plain.Pix[at], G: plain.Pix[at+1], B: plain.Pix[at+2]}))
				continue
			}
			levels = append(levels, Luminance(color.NRGBAModel.Convert(picture.At(x, y)).(color.NRGBA)))
		}
	}
	return levels
}

func boardArea(bounds image.Rectangle) image.Rectangle {
	width, height := float64(bounds.Dx()), float64(bounds.Dy())
	boxWidth, boxHeight := BoardWidth*height/BoardUnits, BoardHeight*height/BoardUnits
	left, top := int(math.RoundToEven((width-boxWidth)/2)), int(math.RoundToEven((height-boxHeight)/2))
	area := image.Rect(left, top, left+int(math.RoundToEven(boxWidth)), top+int(math.RoundToEven(boxHeight)))
	return area.Add(bounds.Min).Intersect(bounds)
}
