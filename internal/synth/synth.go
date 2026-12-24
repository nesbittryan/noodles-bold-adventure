// Package synth makes every sound and all of the music out of nothing, so there are no audio files.
package synth

import (
	"math"
	"math/rand/v2"
	"strings"
)

const Rate = 32000

type wave int

const (
	sine wave = iota
	triangle
	square
	saw
	noise
)

// tone slides from one pitch to another and dies away.
type tone struct {
	wave     wave
	from, to float64
	at, long float64
	loud     float64
}

func mix(tones ...tone) []float32 {
	end := 0.0
	for _, t := range tones {
		end = math.Max(end, t.at+t.long)
	}
	out := make([]float32, int(end*Rate)+1)
	rnd := rand.New(rand.NewPCG(1, 2))
	for _, t := range tones {
		phase, low := 0.0, 0.0
		n := int(t.long * Rate)
		for i := range n {
			k := float64(i) / float64(n)
			hz := t.from * math.Pow(t.to/t.from, k)
			phase += hz / Rate
			f := phase - math.Floor(phase)
			x := 0.0
			switch t.wave {
			case sine:
				x = math.Sin(f * 2 * math.Pi)
			case triangle:
				x = 1 - 4*math.Abs(f-0.5)
			case square:
				x = 0.6
				if f > 0.5 {
					x = -0.6
				}
			case saw:
				x = (2*f - 1) * 0.7
			case noise: // hiss, with everything above the pitch taken off
				low += (rnd.Float64()*2 - 1 - low) * math.Min(1, hz*2*math.Pi/Rate)
				x = low * 1.6
			}
			fade := math.Min(1, float64(i)/(0.003*Rate)) * math.Pow(0.004, k)
			out[int(t.at*Rate)+i] += float32(x * fade * t.loud)
		}
	}
	return out
}

func tune(w wave, loud, gap, long float64, notes ...float64) []tone {
	var out []tone
	for i, hz := range notes {
		out = append(out, tone{w, hz, hz, float64(i) * gap, long, loud})
	}
	return out
}

// Sounds makes all of them.
func Sounds() map[string][]float32 {
	return map[string][]float32{
		"shoot0": mix(tone{triangle, 720, 240, 0, 0.09, 0.3}, tone{noise, 3000, 700, 0, 0.06, 0.32}),
		"shoot4": mix(tone{noise, 2500, 9000, 0, 0.09, 0.7}, tone{noise, 9000, 3500, 0.06, 0.2, 0.6}, tone{triangle, 500, 900, 0, 0.05, 0.25}),
		"squeak": mix(tone{triangle, 1300, 2300, 0, 0.09, 0.35}, tone{triangle, 2200, 1500, 0.1, 0.1, 0.3}, tone{triangle, 1400, 2500, 0.26, 0.09, 0.35}, tone{triangle, 2300, 1500, 0.36, 0.12, 0.3}),
		"shoot1": mix(tone{triangle, 150, 420, 0, 0.16, 0.7}, tone{noise, 1200, 300, 0, 0.12, 0.5}),
		"shoot2": mix(tone{saw, 3200, 300, 0, 0.2, 0.2}, tone{sine, 90, 1400, 0.45, 0.45, 0.07}, tone{triangle, 220, 90, 0, 0.12, 0.9}, tone{noise, 7000, 900, 0, 0.16, 0.8}, tone{saw, 700, 160, 0, 0.09, 0.25}, tone{triangle, 900, 1500, 0.55, 0.05, 0.14}),
		"shoot3": mix(tone{triangle, 320, 150, 0, 0.06, 0.4}, tone{noise, 1800, 700, 0, 0.04, 0.3}),
		"ready":  mix(tune(triangle, 0.34, 0.07, 0.22, 659, 880, 1319)...),
		"wild1":  mix(tone{saw, 200, 1100, 0, 0.35, 0.22}, tone{noise, 900, 6000, 0, 0.4, 0.5}, tone{triangle, 660, 1320, 0.1, 0.3, 0.3}),
		"wild2":  mix(tone{saw, 420, 700, 0, 0.18, 0.3}, tone{saw, 700, 260, 0.16, 0.42, 0.32}, tone{noise, 2600, 1200, 0, 0.5, 0.45}),
		"calm":   mix(tune(triangle, 0.3, 0.1, 0.2, 660, 494)...),
		"swipe":  mix(tone{noise, 2200, 7000, 0, 0.1, 0.55}, tone{triangle, 900, 400, 0.02, 0.06, 0.2}),
		"whiff":  mix(tone{noise, 700, 1900, 0, 0.35, 0.35}, tone{sine, 880, 1320, 0.05, 0.25, 0.12}),
		"blast":  mix(tone{sine, 170, 42, 0, 0.6, 1}, tone{noise, 3000, 200, 0, 0.5, 0.9}, tone{triangle, 1047, 2093, 0, 0.3, 0.3}),
		"mew":    mix(tone{triangle, 1100, 1500, 0, 0.06, 0.12}, tone{triangle, 1500, 950, 0.06, 0.1, 0.12}),
		"splint": mix(tone{noise, 5000, 1500, 0, 0.12, 0.6}, tone{square, 1300, 500, 0, 0.05, 0.15}),
		"shoot5": mix(tone{saw, 500, 2200, 0, 0.08, 0.14}, tone{saw, 1900, 1500, 0.07, 0.2, 0.16}, tone{sine, 2900, 2100, 0.07, 0.34, 0.14}, tone{noise, 5000, 2000, 0.05, 0.25, 0.14}),
		"dry":    mix(tone{square, 180, 140, 0, 0.06, 0.2}, tone{square, 150, 120, 0.09, 0.07, 0.2}),
		"bop":    mix(tone{triangle, 420, 190, 0, 0.07, 0.4}, tone{noise, 2200, 900, 0, 0.03, 0.4}),
		"block":  mix(tone{triangle, 1500, 1300, 0, 0.12, 0.22}, tone{sine, 2300, 2100, 0, 0.14, 0.15}),
		"gone":   mix(tone{triangle, 420, 1250, 0, 0.18, 0.45}, tone{noise, 1800, 5000, 0, 0.16, 0.3}, tone{sine, 1568, 1568, 0.1, 0.2, 0.2}),
		"puff":   mix(tone{noise, 1500, 500, 0, 0.05, 0.22}),
		"boom":   mix(tone{noise, 1800, 90, 0, 0.55, 1.3}, tone{sine, 150, 38, 0, 0.42, 0.9}, tone{triangle, 500, 90, 0, 0.12, 0.3}),
		"ouch":   mix(tone{triangle, 720, 980, 0, 0.1, 0.5}, tone{triangle, 980, 300, 0.1, 0.32, 0.5}, tone{noise, 900, 200, 0, 0.15, 0.4}),
		"jump":   mix(tone{triangle, 230, 480, 0, 0.13, 0.25}),
		"jet":    mix(tone{noise, 1100, 800, 0, 0.17, 0.4}, tone{saw, 95, 110, 0, 0.17, 0.12}),
		"full":   mix(tune(sine, 0.3, 0.07, 0.16, 880, 1319)...),
		"hop":    mix(tone{triangle, 400, 820, 0, 0.12, 0.28}, tone{noise, 2500, 900, 0, 0.09, 0.15}),
		"land":   mix(tone{noise, 480, 120, 0, 0.1, 0.55}),
		"pounce": mix(tone{noise, 900, 4200, 0, 0.2, 0.55}, tone{triangle, 260, 620, 0, 0.14, 0.2}),
		"bounce": mix(tone{triangle, 150, 820, 0, 0.34, 0.5}, tone{sine, 300, 1640, 0.03, 0.3, 0.16}),
		"fell":   mix(tone{triangle, 900, 140, 0, 0.5, 0.4}),
		"eat":    mix(append(tune(square, 0.13, 0.07, 0.1, 880, 1320), tone{noise, 1500, 800, 0, 0.06, 0.2})...),
		"got":    mix(tune(triangle, 0.4, 0.06, 0.16, 392, 523, 659, 1047)...),
		"throw":  mix(tone{noise, 1400, 2800, 0, 0.12, 0.35}, tone{triangle, 640, 420, 0, 0.08, 0.2}),
		"warn1":  mix(tone{saw, 1300, 1900, 0, 0.1, 0.16}, tone{saw, 1300, 2000, 0.13, 0.14, 0.16}),
		"warn2":  mix(tone{noise, 700, 2200, 0, 0.45, 0.4}, tone{triangle, 120, 210, 0, 0.45, 0.3}),
		"warn4":  mix(tone{square, 330, 300, 0, 0.12, 0.2}, tone{square, 440, 400, 0.14, 0.2, 0.2}),
		"roll":   mix(tone{saw, 90, 260, 0, 0.5, 0.25}, tone{noise, 500, 1400, 0, 0.6, 0.45}),
		"arrive": mix(tone{triangle, 320, 640, 0, 0.12, 0.2}, tone{noise, 900, 2500, 0, 0.16, 0.22}),
		"wave":   mix(append(tune(square, 0.13, 0.11, 0.14, 330, 440, 330), tone{square, 587, 587, 0.33, 0.35, 0.15})...),
		"clear":  mix(append(tune(triangle, 0.36, 0.09, 0.2, 523, 659, 784), tone{triangle, 1047, 1047, 0.27, 0.5, 0.36}, tone{triangle, 784, 784, 0.27, 0.5, 0.22})...),
		"offer":  mix(tune(sine, 0.22, 0.07, 0.3, 784, 988, 1175, 1568)...),
		"picked": mix(tune(triangle, 0.36, 0.07, 0.24, 523, 784, 1047, 1319)...),
		"warm":   mix(tone{noise, 500, 3200, 0, 0.7, 0.4}, tone{saw, 90, 240, 0, 0.7, 0.12}),
		"hot":    mix(tune(triangle, 0.3, 0.05, 0.14, 784, 1175)...),
		"burn":   mix(tone{noise, 5200, 500, 0, 0.35, 0.65}, tone{triangle, 260, 70, 0, 0.18, 0.55}, tone{saw, 1400, 200, 0, 0.16, 0.15}),
		"stamp":  mix(tone{sine, 130, 40, 0, 0.32, 0.9}, tone{noise, 700, 120, 0, 0.4, 0.7}),
		"slam":   mix(tone{sine, 110, 32, 0, 0.6, 1.1}, tone{noise, 900, 80, 0, 0.5, 1.1}),
		"call":   mix(tune(square, 0.17, 0.09, 0.1, 900, 700, 960, 720, 1000, 700)...),
		"limb":   mix(tone{triangle, 300, 900, 0, 0.09, 0.4}, tone{noise, 900, 300, 0.06, 0.16, 0.5}, tone{sine, 500, 180, 0.05, 0.2, 0.4}),
		"stun":   mix(tone{sine, 200, 70, 0, 0.3, 0.7}, tone{triangle, 1100, 900, 0.1, 0.12, 0.2}, tone{triangle, 1300, 1000, 0.22, 0.12, 0.2}, tone{triangle, 1100, 800, 0.34, 0.2, 0.2}),
		"nap":    mix(tune(triangle, 0.36, 0.2, 0.4, 440, 392, 330, 262)...),
		"win":    mix(append(tune(triangle, 0.36, 0.13, 0.26, 523, 659, 784, 1047, 784, 1047), tone{triangle, 1319, 1319, 0.78, 0.9, 0.36}, tone{triangle, 1047, 1047, 0.78, 0.9, 0.25})...),
		"zap":    mix(tone{saw, 2600, 500, 0, 0.1, 0.16}, tone{noise, 6000, 3000, 0, 0.08, 0.25}),
		"coin":   mix(tune(square, 0.09, 0.05, 0.07, 1175, 1568)...),
		"buy":    mix(append(tune(triangle, 0.36, 0.06, 0.18, 523, 659, 1047), tone{noise, 3000, 6000, 0.12, 0.12, 0.2})...),
		"pick":   mix(tone{triangle, 600, 720, 0, 0.06, 0.3}),
		"reload": mix(tone{noise, 2600, 900, 0, 0.09, 0.4}, tone{triangle, 420, 260, 0.02, 0.08, 0.3}),
		"stuff":  mix(tone{noise, 900, 1700, 0, 0.06, 0.3}, tone{triangle, 240, 330, 0.01, 0.06, 0.25}),
		"loaded": mix(tone{noise, 3200, 1400, 0, 0.05, 0.5}, tone{triangle, 330, 660, 0.02, 0.09, 0.4}, tone{triangle, 660, 880, 0.1, 0.08, 0.25}),
		"freeze": mix(tone{sine, 2600, 3400, 0, 0.12, 0.25}, tone{sine, 3500, 2900, 0.07, 0.2, 0.2}, tone{noise, 8000, 5000, 0, 0.1, 0.3}),
		"splash": mix(tone{noise, 1200, 5000, 0, 0.25, 0.7}, tone{noise, 6000, 1500, 0.15, 0.35, 0.5}, tone{triangle, 260, 520, 0, 0.18, 0.3}),
		"swap":   mix(tone{noise, 1800, 900, 0, 0.05, 0.25}, tone{triangle, 300, 420, 0.03, 0.05, 0.2}),
	}
}

// Songs, one bar at a time: a chord, and a tune of eight notes to go on top. A dot is a rest and a dash holds the note.
var songs = map[string]struct {
	beat  float64 // beats a minute
	bars  string
	swing float64
	lead  wave
	drums float64
}{
	"title":     {104, "C:e.g.c5-b. Am:a.e.a-g. F:f.a.c5-a. G:g-d.g--. C:e.g.c5-d5. Am:e5.d5.c5-a. F:a.g.f-a. G:g--.b--.", 0.16, triangle, 0.5},
	"garden":    {132, "C:c5.g.e.g. F:a.c5.a-f. C:e.g.c5.e5. G:d5-b.g-.. Am:c5.b.a.e. F:f.a.c5-a. G:b.a.g.b. C:c5---.... Am:e5.e5.d5.c5. Em:b.g.e-g. F:a.a.g.f. G:g-a.b-.. Am:e5.d5.c5.a. Em:g.b.e5-.. F:f5.e5.d5.c5. G:b-d5.g-..", 0.1, square, 1},
	"roofs":     {118, "Am:a--.c5--. F:a--.f--. C:g--.e--. G:d.e.g--. Am:a.c5.e5--. F:c5--.a--. Dm:f.a.d5-c5. E:b--.g#--. Dm:d5--.a--. Am:c5--.e--. Dm:f.g.a--. E:g#.b.e5--. F:c5.a.f-a. G:b.g.d-g. Am:a---e5--- Am:a---....", 0, saw, 1.1},
	"moon":      {92, "Dm:d5---a--- A#:f---d5--- F:c5---a--- C:g---e--- Dm:f-a-d5-e5- A#:f5---d5--- Gm:a#-a-g-d- A:a---c#5---", 0, sine, 0.55},
	"kitchen":   {126, "F:a.c5.a.f. C7:g-e.g-.. F:f.a.c5.f5. C:e5-d5.c5-.. A#:d5.d5.c5.a#. F:a-c5.a-.. G:b.b.a.g. C:c5---.... F:f5.c5.a.c5. D:f#.a.d5-.. G:g.a#.d5.g. C:e.g.c5-.. F:a.a.a#.a. C:g.e.g.a#. F:a-f.a-.. F:f---....", 0.14, square, 1.05},
	"laundry":   {112, "G:d.g.b.g. Em:e.g.b-.. C:e.g.c5.g. D:a-f#.d-.. G:b.d5.b.g. Em:g-b.e5-.. C:c5.b.a.g. D:a---.... C:e5.d5.c5.e5. G:d5-b.g-.. Am:a.c5.e5.c5. D:d5-a.f#-.. G:g.b.d5.g5. C:e5-c5.g-.. D:f#.a.d5.a. G:g---....", 0.12, triangle, 0.9},
	"vet":       {120, "Em:e...g... Em:b..a#.b.. C:c5...g... B:f#..d#.b.. Em:e...g... Am:a..g#.a.. B:b.a.f#.d#. Em:e---.... Am:c5..b.a.. Em:b..a.g.. F:a..g.f.. B:f#.a.b.d#5. Em:e5...b... C:g..a.g.. B:f#.d#.f#.a. Em:g-e.....", 0, square, 0.9},
	"aquarium":  {88, "A#:d5---f5--- F:c5---a--- Gm:a#-a.g--- D#:g---a#--- A#:f-a#-d5-f5- F:e5-d5.c5--- Gm:d5---a#--- F:a---c5---", 0, sine, 0.5},
	"christmas": {138, "D:a.d5.a.f#. G:b.d5.b.g. A:c#5.e5.c#5.a. D:d5-a.f#-.. Bm:f#.b.d5.b. G:g.b.d5-.. A:e5.d5.c#5.b. A:a---.... D:d5.d5.e5.d5. G:b-d5.g-.. D:a.a.b.a. A:e-a.c#5-.. G:b.c#5.d5.b. D:a-f#.d-.. A:e.g.c#5.a. D:d5---....", 0.15, triangle, 1.1},
	"oak":       {150, "Dm:d.d.f.d. Dm:a-g.f-e. A#:d.d.f.a#. A:a-g.e-c#. Dm:d.d.f.a. Gm:a#-a.g-a#. A:a.c#5.e5.c#5. Dm:d5---.... Gm:g.a#.d5.a#. Dm:f.a.d5.a. A:e.a.c#5.e5. Dm:d5-a.f-.. Gm:d5.d5.a#.g. Dm:a.a.f.d. A:e5.c#5.a.g. A:e-g.a-..", 0, square, 1.35},
}

var steps = map[string]int{"c": 0, "c#": 1, "d": 2, "d#": 3, "e": 4, "f": 5, "f#": 6, "g": 7, "g#": 8, "a": 9, "a#": 10, "b": 11}

func hz(semitone int) float64 { return 440 * math.Pow(2, float64(semitone-9)/12) }

// Song writes out a piece of music that can go round for ever.
func Song(name string) []float32 {
	s := songs[name]
	half := 60 / s.beat / 2 // eight of these to a bar
	bars := strings.Fields(s.bars)
	size := int(half * 8 * float64(len(bars)) * Rate)
	out := make([]float32, size)
	rnd := rand.New(rand.NewPCG(3, 4))
	play := func(w wave, f, at, long, loud, soft float64) {
		n, phase, low := int(long*Rate), 0.0, 0.0
		from := int(at * Rate)
		for i := range n {
			t := float64(i) / Rate
			phase += f * (1 + 0.004*math.Sin(t*33)*math.Min(1, t*4)) / Rate
			k := phase - math.Floor(phase)
			x := 0.0
			switch w {
			case sine:
				x = math.Sin(2*math.Pi*k) + 0.3*math.Sin(4*math.Pi*k)
			case triangle:
				x = 1 - 4*math.Abs(k-0.5)
			case square:
				x = 0.7
				if k > 0.35 {
					x = -0.4
				}
			case saw:
				x = 2*k - 1
			}
			low += (x - low) * soft
			fade := math.Min(1, t/0.008) * math.Exp(-t*2.2) * math.Min(1, float64(n-i)/(0.02*Rate))
			out[(from+i)%size] += float32(low * fade * loud)
		}
	}
	hit := func(at, long, soft, loud float64, thud bool) {
		n, low, phase := int(long*Rate), 0.0, 0.0
		from := int(at * Rate)
		for i := range n {
			k := float64(i) / float64(n)
			low += (rnd.Float64()*2 - 1 - low) * soft
			x := low
			if thud {
				phase += (45 + 120*math.Exp(-k*9)) / Rate
				x = math.Sin(phase*2*math.Pi) * 1.4
			} else if soft > 0.8 {
				x = (rnd.Float64()*2 - 1) - low*0.2
			}
			out[(from+i)%size] += float32(x * math.Exp(-k*6) * loud)
		}
	}
	for b, bar := range bars {
		chord, notes, _ := strings.Cut(bar, ":")
		start := float64(b) * 8 * half
		root := steps[strings.ToLower(strings.TrimSuffix(chord, "m"))]
		third := 4
		if strings.HasSuffix(chord, "m") {
			third = 3
		}
		when := func(i int) float64 {
			t := start + float64(i)*half
			if i%2 == 1 {
				t += half * s.swing
			}
			return t
		}
		for i, n := range []int{0, 0, 7, 0, 12, 0, 7, 5} { // the bass
			if i%2 == 0 || (s.drums > 0.9 && i != 1) {
				play(triangle, hz(root+n-24), when(i), half*1.1, 0.3, 0.5)
			}
		}
		for i := range 8 { // broken chords, quietly
			n := []int{0, third, 7, 12, 7, third, 12, 7}[i]
			play(triangle, hz(root+n), when(i), half*1.5, 0.06, 0.4)
		}
		for i := range 8 {
			if s.drums > 0.9 {
				hit(when(i), 0.05, 0.9, 0.05*s.drums, false)
			}
			if i%4 == 0 || (s.drums > 1.2 && i == 3) {
				hit(when(i), 0.2, 1, 0.3*s.drums, true)
			}
			if i%4 == 2 {
				hit(when(i), 0.14, 0.45, 0.17*s.drums, false)
			}
		}
		// the tune
		i := 0
		for p := 0; p < len(notes) && i < 8; {
			c := notes[p]
			if c == '.' || c == '-' {
				i++
				p++
				continue
			}
			q := p + 1
			if q < len(notes) && notes[q] == '#' {
				q++
			}
			n := steps[notes[p:q]]
			if q < len(notes) && notes[q] == '5' {
				n += 12
				q++
			}
			long := 1
			for q+long-1 < len(notes) && notes[q+long-1] == '-' {
				long++
			}
			loud := map[wave]float64{sine: 0.13, triangle: 0.2, square: 0.085, saw: 0.075}[s.lead]
			play(s.lead, hz(n), when(i), half*float64(long)*1.25, loud, 0.35)
			play(s.lead, hz(n), when(i)+half*1.5, half*float64(long), loud*0.22, 0.2) // an echo
			i++
			p = q
		}
	}
	return out
}
