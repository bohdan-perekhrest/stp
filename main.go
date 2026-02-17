package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"math"
	"os"
	"strings"

	"github.com/h2non/filetype"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomonobold"
)

const bufSize = 2049

var separator = []byte("\n\n")

type Slide struct {
	data        []byte // may be a plain text or a path to file
	renderImage bool
}

type Presentation struct {
	Slides   []Slide
	Current  int
	imgCache map[int]*ebiten.Image
	fontFace *text.GoTextFace
}

func NewPresentation() *Presentation {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(gomonobold.TTF))
	if err != nil {
		log.Fatal(err)
	}
	return &Presentation{
		Slides:   []Slide{},
		Current:  0,
		imgCache: make(map[int]*ebiten.Image),
		fontFace: &text.GoTextFace{
			Source: src,
			Size:   64,
		},
	}
}

func NewSlide(data []byte, renderImage bool) Slide {
	return Slide{
		data:        data,
		renderImage: renderImage,
	}
}

func processSlide(data []byte, p *Presentation) {
	sign := string(data[0])
	switch sign {
	case "#":
		// Skip if "#" in the start of the line
	case "@":
		filepath := string(data[1:])
		buf, err := os.ReadFile(filepath)
		if err != nil {
			// if something wrong with opening a file we render an empty slice
			p.Slides = append(p.Slides, NewSlide([]byte("\n"), false))
			return
		}
		if filetype.IsImage(buf) {
			p.Slides = append(p.Slides, NewSlide(buf, true))
		} else {
			p.Slides = append(p.Slides, NewSlide([]byte("\n"), false))
		}
	case "\\":
		// Render empty slice
		p.Slides = append(p.Slides, NewSlide([]byte("\n"), false))
	default:
		p.Slides = append(p.Slides, NewSlide(data, false))
	}
}

func readFile(filepath string, p *Presentation) error {
	file, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("%v", err)
	}
	defer file.Close()

	buff := make([]byte, bufSize)
	var data []byte

	for {
		n, err := file.Read(buff)
		if err != nil && err != io.EOF {
			return fmt.Errorf("%v", err)
		}

		data = append(data, buff[:n]...)

		for {
			idx := bytes.Index(data, separator)
			if idx == -1 {
				break
			}
			processSlide(data[:idx], p)
			data = data[idx+len(separator):]
		}

		if err == io.EOF {
			if len(data) > 0 {
				processSlide(data, p)
			}
			break
		}
	}
	return nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: stp [FILE]")
		os.Exit(1)
	}

	presentation := NewPresentation()
	err := readFile(os.Args[1], presentation)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	ebiten.SetFullscreen(true)
	if err := ebiten.RunGame(presentation); err != nil {
		log.Fatal(err)
	}
}

func (p *Presentation) Update() error {
	// Next slide: Right
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) && p.Current < len(p.Slides)-1 {
		p.Current++
	}

	// Previous slide: Left
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) && p.Current > 0 {
		p.Current--
	}

	// Quit: Q
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		return ebiten.Termination
	}

	return nil
}

func (p *Presentation) Draw(screen *ebiten.Image) {
	screen.Fill(image.White.C)

	if len(p.Slides) == 0 {
		return
	}

	slide := p.Slides[p.Current]
	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()

	if slide.renderImage {
		p.drawImage(screen, p.Current, slide.data, sw, sh)
	} else {
		content := strings.TrimSpace(string(slide.data))
		if content != "" {
			p.drawText(screen, content, sw, sh)
		}
	}
}

func (p *Presentation) drawText(screen *ebiten.Image, content string, sw, sh int) {
	padding := float64(sw) * 0.1
	maxW := float64(sw) - padding*2
	maxH := float64(sh) - padding*2

	// Start with base size and scale down if text doesn't fit
	face := *p.fontFace
	for face.Size > 8 {
		w, h := text.Measure(content, &face, face.Size*1.5)
		if w <= maxW && h <= maxH {
			break
		}
		face.Size -= 2
	}

	w, h := text.Measure(content, &face, face.Size*1.5)
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(sw)/2-w/2, float64(sh)/2-h/2)
	op.ColorScale.ScaleWithColor(image.Black.C)
	op.LineSpacing = face.Size * 1.5
	text.Draw(screen, content, &face, op)
}

func (p *Presentation) drawImage(screen *ebiten.Image, idx int, data []byte, sw, sh int) {
	img, ok := p.imgCache[idx]
	if !ok {
		decoded, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return
		}
		img = ebiten.NewImageFromImage(decoded)
		p.imgCache[idx] = img
	}

	iw, ih := img.Bounds().Dx(), img.Bounds().Dy()
	scaleX := float64(sw) / float64(iw)
	scaleY := float64(sh) / float64(ih)
	scale := math.Min(scaleX, scaleY)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	// Center the image
	op.GeoM.Translate(
		(float64(sw)-float64(iw)*scale)/2,
		(float64(sh)-float64(ih)*scale)/2,
	)
	screen.DrawImage(img, op)
}

func (p *Presentation) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

func (p *Presentation) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	return outsideWidth * 2, outsideHeight * 2
}
