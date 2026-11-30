package smash

import "testing"

func TestSpawnAndExpire(t *testing.T) {
	m := NewModel(1)
	for i := 0; i < 500; i++ {
		m.Spawn(rune('A'+i%26), -1, -1)
	}
	if len(m.Pops) > MaxPops || m.Count != 500 {
		t.Fatalf("pops %d count %d", len(m.Pops), m.Count)
	}
	for i := 0; i < 100; i++ {
		m.Update(0.1)
	}
	if len(m.Pops) != 0 {
		t.Fatalf("pops should expire, %d left", len(m.Pops))
	}
}

func TestLetterlessKeyNeverDrawsALetter(t *testing.T) {
	m := NewModel(2)
	for i := 0; i < 200; i++ {
		m.Spawn(0, 0.5, 0.5)
	}
	for _, p := range m.Pops {
		if p.Shape == ShapeLetter {
			t.Fatal("letter shape without a label")
		}
	}
}

func TestNotesInRange(t *testing.T) {
	for vk := uint32(0); vk < 256; vk++ {
		if n := NoteFor(vk); n < 200 || n > 1000 {
			t.Fatalf("note %d out of range", n)
		}
	}
}

func TestDrawDoesNotPanic(t *testing.T) {
	m := NewModel(3)
	for i := 0; i < 30; i++ {
		m.Spawn(rune('A'+i%26), -1, -1)
		m.Update(0.05)
	}
	c := NewCanvas(240, 135, 1)
	Draw(c, m)
}
