package smash

import (
	"math"
	"math/rand"
)

// Shapes a key press can turn into.
const (
	ShapeLetter = iota
	ShapeStar
	ShapeHeart
	ShapeBlob
	ShapeRing
	NumShapes
)

// Pop is one thing on the screen. X and Y are 0..1 across the stage.
type Pop struct {
	X, Y, VX, VY float64
	Age, Life    float64
	Size         float64
	Shape, Hue   int
	Label        rune
	Spin         float64
}

// Notes is a pentatonic scale in hertz, so any mash sounds fine together.
var Notes = []int{262, 294, 330, 392, 440, 523, 587, 659, 784, 880}

// NoteFor maps a key code to a note.
func NoteFor(vk uint32) int { return Notes[int(vk)%len(Notes)] }

// Model holds everything on screen. It has no Windows code.
type Model struct {
	Pops  []Pop
	Count int // how many things the kid has made
	t     float64
	rnd   *rand.Rand
}

// MaxPops bounds the screen so a long mash never slows down.
const MaxPops = 60

// NewModel starts an empty stage.
func NewModel(seed int64) *Model { return &Model{rnd: rand.New(rand.NewSource(seed))} }

// Spawn adds a pop. label is drawn for letter pops (letters and digits only).
func (m *Model) Spawn(label rune, x, y float64) {
	shape := m.rnd.Intn(NumShapes)
	if label != 0 && m.rnd.Intn(3) > 0 {
		shape = ShapeLetter
	}
	if shape == ShapeLetter && label == 0 {
		shape = ShapeBlob
	}
	if x < 0 {
		x = 0.1 + 0.8*m.rnd.Float64()
	}
	if y < 0 {
		y = 0.15 + 0.7*m.rnd.Float64()
	}
	m.Pops = append(m.Pops, Pop{
		X: x, Y: y, VX: (m.rnd.Float64() - 0.5) * 0.12, VY: -0.05 - m.rnd.Float64()*0.1,
		Life: 2.2 + m.rnd.Float64()*1.4, Size: 0.7 + m.rnd.Float64()*0.6,
		Shape: shape, Hue: m.rnd.Intn(len(Colors)), Label: label,
		Spin: (m.rnd.Float64() - 0.5) * 2,
	})
	m.Count++
	if len(m.Pops) > MaxPops {
		m.Pops = m.Pops[len(m.Pops)-MaxPops:]
	}
}

// Update moves everything by dt seconds.
func (m *Model) Update(dt float64) {
	if dt > 0.1 {
		dt = 0.1
	}
	m.t += dt
	keep := m.Pops[:0]
	for _, p := range m.Pops {
		p.Age += dt
		if p.Age >= p.Life {
			continue
		}
		p.X += p.VX * dt
		p.Y += p.VY * dt
		keep = append(keep, p)
	}
	m.Pops = keep
}

// Time is the model clock.
func (m *Model) Time() float64 { return m.t }

// Pop animation: grows with a bounce, holds, then shrinks away.
func (p Pop) Scale() float64 {
	k := p.Age / p.Life
	grow := math.Min(1, p.Age/0.25)
	bounce := 1 + 0.25*math.Sin(grow*math.Pi)
	out := 1.0
	if k > 0.75 {
		out = 1 - (k-0.75)/0.25
	}
	return grow * bounce * out * p.Size
}
