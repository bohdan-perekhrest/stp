package main

import (
	"os"
	"fmt"
	"errors"
	"io"
	"bytes"

	"github.com/h2non/filetype"
)

const bufSize = 24
var separator = []byte("\n\n")

func checkFileExists(filepath string) bool {
	_, error := os.Stat(filepath)
	return !errors.Is(error, os.ErrNotExist)
}

func processSlice(data []byte) {
	sign := string(data[0])
	switch sign {
	case "#":
		// Skip if "#" in the start of the line
	case "@":
		filepath := string(data[1:])
		buf, err := os.ReadFile(filepath)
		if err != nil {
			// if something wrong with opening a file we render an empty slice
			fmt.Printf("\n")
		}
		if filetype.IsImage(buf) {
			fmt.Println(filepath)
		} else {
			// render empty slice
			fmt.Printf("\n")
		}
	case "\\":
		// Render empty slice
		fmt.Printf("\n")
	default:
		fmt.Println(string(data))
	}
}

func readFile(file io.Reader) error {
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
			processSlice(data[:idx])
			data = data[idx+len(separator):]
		}

		if err == io.EOF {
			if len(data) > 0 {
				processSlice(data)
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

	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer file.Close()

	err = readFile(file)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
