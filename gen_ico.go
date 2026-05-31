//go:build ignore

// Generates Icon.ico (256x256, PNG-compressed) used as the Windows app icon.
// Run with: go run gen_ico.go
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	const size = 256
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Dark background.
	bg := color.RGBA{45, 45, 45, 255}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, bg)
		}
	}

	// Light horizontal "text" lines, like a note.
	line := color.RGBA{200, 200, 200, 255}
	for y := 50; y < size-50; y += 40 {
		shortRow := (y-50)%80 == 0 // every other line is shorter
		for x := 50; x < size-50; x++ {
			if shortRow && x > size-110 {
				continue
			}
			img.Set(x, y, line)
			img.Set(x, y+1, line)
			img.Set(x, y+2, line)
		}
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		panic(err)
	}
	pngData := pngBuf.Bytes()

	var ico bytes.Buffer
	// ICONDIR header.
	binary.Write(&ico, binary.LittleEndian, uint16(0)) // reserved
	binary.Write(&ico, binary.LittleEndian, uint16(1)) // type: icon
	binary.Write(&ico, binary.LittleEndian, uint16(1)) // image count
	// ICONDIRENTRY.
	ico.WriteByte(0)                                              // width  (0 = 256)
	ico.WriteByte(0)                                              // height (0 = 256)
	ico.WriteByte(0)                                              // color count
	ico.WriteByte(0)                                              // reserved
	binary.Write(&ico, binary.LittleEndian, uint16(1))            // color planes
	binary.Write(&ico, binary.LittleEndian, uint16(32))           // bits per pixel
	binary.Write(&ico, binary.LittleEndian, uint32(len(pngData))) // image size
	binary.Write(&ico, binary.LittleEndian, uint32(22))           // offset (6 + 16)
	ico.Write(pngData)

	if err := os.WriteFile("Icon.ico", ico.Bytes(), 0o644); err != nil {
		panic(err)
	}
}
