package main

import (
	"fmt"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"stp/internal/parser"
	"stp/internal/presentation"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: stp [FILE]")
		os.Exit(1)
	}

	slides, err := parser.Parse(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	ebiten.SetFullscreen(true)
	if err := ebiten.RunGame(presentation.NewPresentation(slides)); err != nil {
		log.Fatal(err)
	}
}
