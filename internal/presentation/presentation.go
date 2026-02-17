package presentation

import (
	"bytes"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomonobold"

	"stp/internal/slide"
)

type Presentation struct {
	slides   []slide.Slide
	current  int
	imgCache map[int]*ebiten.Image
	fontFace *text.GoTextFace
}

func NewPresentation(slides []slide.Slide) *Presentation {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(gomonobold.TTF))
	if err != nil {
		log.Fatal(err)
	}
	return &Presentation{
		slides:   slides,
		imgCache: make(map[int]*ebiten.Image),
		fontFace: &text.GoTextFace{
			Source: src,
			Size:   64,
		},
	}
}

func (p *Presentation) Update() error {
	// Next slide: Right
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) && p.current < len(p.slides)-1 {
		p.current++
	}

	// Previous slide: Left
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) && p.current > 0 {
		p.current--
	}

	// Quit: Q
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		return ebiten.Termination
	}

	return nil
}

func (p *Presentation) Draw(screen *ebiten.Image) {
	screen.Fill(whiteColor)

	if len(p.slides) == 0 {
		return
	}

	s := &p.slides[p.current]
	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()

	if s.RenderImage {
		p.drawImage(screen, p.current, s.Data, sw, sh)
	} else {
		p.drawText(screen, s, sw, sh)
	}
}

func (p *Presentation) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

func (p *Presentation) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	scale := ebiten.Monitor().DeviceScaleFactor()
	return outsideWidth * scale, outsideHeight * scale
}
