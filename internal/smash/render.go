package smash

import "math"

// Colors are bright and friendly on the dark stage.
var Colors = []Color{
	RGB(0xFF5C8A), RGB(0xFFB400), RGB(0x39E58C), RGB(0x38BDF8),
	RGB(0xA78BFA), RGB(0xFF7A45), RGB(0xFFE14D), RGB(0x2DD4BF),
}

func star(cx, cy, r, rot float64) []Point {
	pts := make([]Point, 0, 10)
	for i := 0; i < 10; i++ {
		a := rot + float64(i)*math.Pi/5 - math.Pi/2
		rr := r
		if i%2 == 1 {
			rr = r * 0.45
		}
		pts = append(pts, Point{cx + math.Cos(a)*rr, cy + math.Sin(a)*rr})
	}
	return pts
}

// Draw paints the stage.
func Draw(c *Canvas, m *Model) {
	w, h := float64(c.W), float64(c.H)
	t := m.Time()
	c.Fill(0, 0, w, h, RGB(0x0E1030), func(x, y float64) bool { return true })
	// slow drifting dots so the screen is never empty
	for i := 0; i < 14; i++ {
		fx := math.Mod(float64(i)*0.173+t*0.01*float64(1+i%3), 1)
		fy := math.Mod(float64(i)*0.311+math.Sin(t*0.3+float64(i))*0.05+0.5, 1)
		col := Colors[i%len(Colors)].WithA(0.10)
		c.Circle(fx*w, fy*h, h*(0.03+0.01*float64(i%4)), col)
	}
	base := h * 0.16
	for _, p := range m.Pops {
		s := p.Scale()
		if s <= 0 {
			continue
		}
		col := Colors[p.Hue%len(Colors)]
		x, y := p.X*w, p.Y*h
		r := base * s
		for i := 4; i >= 1; i-- {
			c.Circle(x, y, r*(1+0.12*float64(i)), col.WithA(0.05))
		}
		rot := p.Spin * p.Age
		switch p.Shape {
		case ShapeLetter:
			c.RoundRect(x-r*0.8, y-r*0.95, x+r*0.8, y+r*0.95, r*0.3, col)
			k := r * 0.22
			tw := TextWidth(string(p.Label), k) - k
			DrawText(c, string(p.Label), x-tw/2, y-3.5*k, k, RGB(0xFFFFFF))
		case ShapeStar:
			c.Poly(star(x, y, r, rot), col)
			c.Poly(star(x, y, r*0.5, rot), Mix(col, RGB(0xFFFFFF), 0.5))
		case ShapeHeart:
			c.Circle(x-r*0.35, y-r*0.2, r*0.45, col)
			c.Circle(x+r*0.35, y-r*0.2, r*0.45, col)
			c.Poly([]Point{{x - r*0.78, y - r*0.02}, {x + r*0.78, y - r*0.02}, {x, y + r*0.85}}, col)
		case ShapeRing:
			c.Ring(x, y, r, r, r*0.22, col)
			c.Ring(x, y, r*0.5, r*0.5, r*0.12, Mix(col, RGB(0xFFFFFF), 0.4))
		default:
			c.Ellipse(x, y, r, r*(0.85+0.1*math.Sin(t*6+p.Spin*5)), 0, col)
			c.Circle(x-r*0.3, y-r*0.2, r*0.12, RGB(0x20203A))
			c.Circle(x+r*0.3, y-r*0.2, r*0.12, RGB(0x20203A))
			c.Ellipse(x, y+r*0.25, r*0.2, r*0.1, 0, RGB(0x20203A))
		}
	}
}
