package presentation

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"stp/internal/slide"
)

var (
	whiteColor = image.White.C
	blackColor = image.Black.C
)

func (p *Presentation) drawText(screen *ebiten.Image, s *slide.Slide, sw, sh int) {
	content := strings.TrimSpace(string(s.Data))
	if content == "" {
		return
	}

	face := *p.fontFace

	if s.FontSize > 0 {
		face.Size = s.FontSize
	} else {
		padding := float64(sw) * 0.1
		maxW := float64(sw) - padding*2
		maxH := float64(sh) - padding*2

		for face.Size > 8 {
			w, h := text.Measure(content, &face, face.Size*1.5)
			if w <= maxW && h <= maxH {
				break
			}
			face.Size -= 2
		}
		s.FontSize = face.Size
	}

	w, h := text.Measure(content, &face, face.Size*1.5)
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(sw)/2-w/2, float64(sh)/2-h/2)
	op.ColorScale.ScaleWithColor(blackColor)
	op.LineSpacing = face.Size * 1.5
	text.Draw(screen, content, &face, op)
}

func (p *Presentation) drawImage(screen *ebiten.Image, idx int, data []byte, sw, sh int) {
	img, ok := p.imgCache[idx]
	if !ok {
		f, err := os.Open(string(data))
		if err != nil {
			log.Printf("failed to open image for slide %d: %v", idx+1, err)
			return
		}
		decoded, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			log.Printf("failed to decode image for slide %d: %v", idx+1, err)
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
	op.GeoM.Translate(
		(float64(sw)-float64(iw)*scale)/2,
		(float64(sh)-float64(ih)*scale)/2,
	)
	screen.DrawImage(img, op)
}
