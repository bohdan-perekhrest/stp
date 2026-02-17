package parser

import (
	"bytes"
	"fmt"
	"os"

	"github.com/h2non/filetype"

	"stp/internal/slide"
)

var separator = []byte("\n\n")

func Parse(filepath string) ([]slide.Slide, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", filepath, err)
	}

	var slides []slide.Slide
	parts := bytes.Split(data, separator)
	for _, part := range parts {
		if s, ok := processSlide(part); ok {
			slides = append(slides, s)
		}
	}
	return slides, nil
}

func processSlide(data []byte) (slide.Slide, bool) {
	if len(data) == 0 {
		return slide.Slide{}, false
	}
	switch data[0] {
	case '#':
		// comment, skip
		return slide.Slide{}, false
	case '@':
		filepath := string(data[1:])
		f, err := os.Open(filepath)
		if err != nil {
			return slide.Slide{}, true
		}
		head := make([]byte, 261) // filetype needs at most 261 bytes
		n, _ := f.Read(head)
		f.Close()
		if filetype.IsImage(head[:n]) {
			return slide.Slide{Data: []byte(filepath), RenderImage: true}, true
		}
		return slide.Slide{}, true
	case '\\':
		return slide.Slide{}, true
	default:
		return slide.Slide{Data: data}, true
	}
}
