package smash

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"os"
	"sort"
)

// FrameImage renders the model as an NRGBA image.
func FrameImage(m *Model, w, h, ss int) *image.NRGBA {
	c := NewCanvas(w, h, ss)
	Draw(c, m)
	return c.Downsample()
}

// buildPalette picks the 255 most used colors across all frames, so the GIF
// uses only colors the drawing really has and needs no dithering.
func buildPalette(imgs []*image.NRGBA) color.Palette {
	count := map[uint32]int{}
	for _, im := range imgs {
		for i := 0; i+3 < len(im.Pix); i += 4 {
			count[uint32(im.Pix[i])<<16|uint32(im.Pix[i+1])<<8|uint32(im.Pix[i+2])]++
		}
	}
	keys := make([]uint32, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if count[keys[i]] != count[keys[j]] {
			return count[keys[i]] > count[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) > 255 {
		keys = keys[:255]
	}
	pal := make(color.Palette, 0, len(keys))
	for _, k := range keys {
		pal = append(pal, color.RGBA{uint8(k >> 16), uint8(k >> 8), uint8(k), 255})
	}
	return pal
}

func quantize(img *image.NRGBA, pal color.Palette) *image.Paletted {
	p := image.NewPaletted(img.Bounds(), pal)
	draw.Draw(p, p.Bounds(), img, image.Point{}, draw.Src)
	return p
}

// WriteDemoGIF mashes some pretend keys for the README clip.
func WriteDemoGIF(path string) error {
	const w, h, fps = 320, 180, 12
	m := NewModel(11)
	keys := "LUMIO SMASH 123 ABC"
	var raw []*image.NRGBA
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
		raw = append(raw, FrameImage(m, w, h, 2))
	}
	pal := buildPalette(raw)
	var frames []*image.Paletted
	for _, r := range raw {
		frames = append(frames, quantize(r, pal))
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
