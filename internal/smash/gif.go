package smash

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"os"
)

// FrameImage renders the model as an NRGBA image.
func FrameImage(m *Model, w, h, ss int) *image.NRGBA {
	c := NewCanvas(w, h, ss)
	Draw(c, m)
	return c.Downsample()
}

func quantize(img *image.NRGBA) *image.Paletted {
	pal := make(color.Palette, 0, 256)
	for r := 0; r < 6; r++ {
		for g := 0; g < 7; g++ {
			for b := 0; b < 6; b++ {
				pal = append(pal, color.RGBA{uint8(r * 51), uint8(g * 42), uint8(b * 51), 255})
			}
		}
	}
	p := image.NewPaletted(img.Bounds(), pal)
	draw.FloydSteinberg.Draw(p, p.Bounds(), img, image.Point{})
	return p
}

// WriteDemoGIF mashes some pretend keys for the README clip.
func WriteDemoGIF(path string) error {
	const w, h, fps = 320, 180, 12
	m := NewModel(11)
	keys := "LUMIO SMASH 123 ABC"
	var frames []*image.Paletted
	ki := 0
	for f := 0; f < 6*fps; f++ {
		if f%3 == 0 && ki < len(keys) {
			r := rune(keys[ki])
			ki++
			if r == ' ' {
				r = 0
			}
			m.Spawn(r, -1, -1)
		}
		if f == 40 || f == 44 {
			m.Spawn(0, 0.5, 0.5)
		}
		m.Update(1.0 / fps)
		frames = append(frames, quantize(FrameImage(m, w, h, 2)))
	}
	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	delays := make([]int, len(frames))
	for i := range delays {
		delays[i] = 100 / fps
	}
	return gif.EncodeAll(fh, &gif.GIF{Image: frames, Delay: delays})
}
