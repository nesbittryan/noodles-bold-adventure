package synth

import (
	"math"
	"strings"
	"testing"
)

func check(t *testing.T, name string, s []float32) {
	t.Helper()
	top := 0.0
	for _, x := range s {
		if math.IsNaN(float64(x)) {
			t.Fatalf("%s is broken", name)
		}
		top = math.Max(top, math.Abs(float64(x)))
	}
	if top < 0.02 || top > 1.9 {
		t.Errorf("%s: the loudest moment is %.2f", name, top)
	}
}
func TestSounds(t *testing.T) {
	for name, s := range Sounds() {
		check(t, name, s)
	}
}
func TestSongs(t *testing.T) {
	for name, s := range songs {
		for _, bar := range strings.Fields(s.bars) {
			_, notes, _ := strings.Cut(bar, ":")
			n := 0
			for _, c := range notes {
				if c != '#' && c != '5' {
					n++
				}
			}
			if n != 8 {
				t.Errorf("%s: %q has %d steps and not 8", name, bar, n)
			}
		}
		check(t, name, Song(name))
	}
}
