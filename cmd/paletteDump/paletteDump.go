package main

import (
	_ "flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"

	"github.com/stefan-muehlebach/gg"
	"github.com/stefan-muehlebach/gg/colors"
	"github.com/stefan-muehlebach/gg/fonts"
	"github.com/stefan-muehlebach/mandel"
)

const (
	NumColumns     = 3
	ColorBarWidth  = 1024
	ColorBarHeight = 100
	TextHeight     = 30
	Padding        = 10
	StripeWidth    = ColorBarWidth + 2*Padding
	StripeHeight   = ColorBarHeight + TextHeight + 2*Padding
)

func main() {
	numPals := len(mandel.PalNames)
	numRows := numPals / NumColumns
	if numPals%NumColumns != 0 {
		numRows += 1
	}
	imgWidth := NumColumns * StripeWidth
	imgHeight := numRows * StripeHeight
	img := image.NewRGBA(image.Rect(0, 0, imgWidth, imgHeight))
	gc := gg.NewContextForRGBA(img)

	gc.SetFillColor(colors.WhiteSmoke)
	gc.Clear()
    face, _ := fonts.NewFace(fonts.GoRegular, 18.0)
    gc.SetTextColor(colors.Black)
	gc.SetFontFace(face)

    mapFnc := colors.NewMapper(0.0, ColorBarWidth, 0.0, 1.0, false)

	for i, palName := range mandel.PalNames {
		col := i / numRows
		row := i % numRows
		x0 := float64(col * StripeWidth)
		y0 := float64(row * StripeHeight)

		gc.SetStrokeWidth(1.0)
		gc.DrawRectangle(x0, y0, StripeWidth, StripeHeight)
		gc.FillStroke()

		fmt.Printf("  [%2d]: %s\n", i, palName)
		pal, ok := mandel.PalMap[palName]
		if ! ok {
			log.Fatalf("couldn't find palette in map")
		}

		for x := 0; x < ColorBarWidth; x++ {
			color := pal.Color(mapFnc(float64(x)))
			for y := 0; y < ColorBarHeight; y++ {
				img.Set(int(x0+Padding)+x, int(y0+TextHeight+Padding)+y, color)
			}
		}
		gc.SetStrokeColor(colors.DarkSlateGrey)
		gc.SetStrokeWidth(3.0)
		gc.DrawRectangle(x0+Padding, y0+TextHeight+Padding, ColorBarWidth, ColorBarHeight)
		gc.Stroke()

		gc.DrawStringAnchored(pal.Name(), x0+Padding, y0+Padding+TextHeight-Padding, 0.0, 0.0)
		gc.DrawStringAnchored(pal.Type().String(), x0+StripeWidth-Padding,
			y0+Padding+TextHeight-Padding, 1.0, 0.0)
	}
	fileName := "paletteDump.png"
	fh, err := os.Create(fileName)
	if err != nil {
		log.Fatalf("couldn't create file: %v", err)
	}
	png.Encode(fh, img)
	fh.Close()
}
