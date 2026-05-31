//go:build ignore

package main
import ("image"; "image/color"; "image/png"; "os")
func main() { width, height := 512, 512; img := image.NewRGBA(image.Rect(0, 0, width, height)); for y := 0; y < height; y++ { for x := 0; x < width; x++ { img.Set(x, y, color.RGBA{45, 45, 45, 255}) } }; for y := 100; y < height-100; y += 80 { for x := 100; x < width-100; x++ { if y%160 == 100 && x > 300 { continue }; img.Set(x, y, color.RGBA{200, 200, 200, 255}); img.Set(x, y+1, color.RGBA{200, 200, 200, 255}) } }; f, _ := os.Create("Icon.png"); defer f.Close(); png.Encode(f, img) }
