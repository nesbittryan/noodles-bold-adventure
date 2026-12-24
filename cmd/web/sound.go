//go:build js && wasm

package main

import (
	"math"
	"syscall/js"
	"time"
	"unsafe"

	"github.com/nesbittryan/noodles-bold-adventure/internal/synth"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// speaker plays the sounds. Browsers keep quiet until the first click or key.
type speaker struct {
	ctx         js.Value
	loud, music js.Value
	ready       map[string]js.Value // sounds and songs the browser can play
	raw         map[string][]float32
	last        map[string]float64
	song        string
	playing     js.Value
	Loud, Music float64
	hush        bool
}

func newSpeaker() *speaker {
	return &speaker{ready: map[string]js.Value{}, raw: synth.Sounds(), last: map[string]float64{}}
}

// compose writes the music in the background, a piece at a time.
func (s *speaker) compose() {
	for _, name := range []string{"title", "garden", "roofs", "moon", "oak", "kitchen", "laundry", "vet", "aquarium", "christmas"} {
		s.raw["song "+name] = synth.Song(name)
		if name == s.song {
			s.start()
		}
		time.Sleep(60 * time.Millisecond)
	}
}

func (s *speaker) wake() {
	if s.ctx.Truthy() {
		if s.ctx.Get("state").String() == "suspended" {
			s.ctx.Call("resume")
		}
		return
	}
	make := window.Get("AudioContext")
	if !make.Truthy() {
		return
	}
	s.ctx = make.New()
	s.loud, s.music = s.ctx.Call("createGain"), s.ctx.Call("createGain")
	press := s.ctx.Call("createDynamicsCompressor")
	s.loud.Call("connect", press)
	s.music.Call("connect", press)
	press.Call("connect", s.ctx.Get("destination"))
	s.levels()
	s.start()
}

func (s *speaker) levels() {
	if !s.ctx.Truthy() {
		return
	}
	m := s.Music * s.Music * 0.7
	if s.hush {
		m *= 0.35
	}
	now := s.ctx.Get("currentTime")
	s.loud.Get("gain").Call("setTargetAtTime", s.Loud*s.Loud*0.9, now, 0.03)
	s.music.Get("gain").Call("setTargetAtTime", m, now, 0.15)
}

func (s *speaker) buffer(name string) js.Value {
	if b, ok := s.ready[name]; ok {
		return b
	}
	list, ok := s.raw[name]
	if !ok {
		return js.Null()
	}
	data := window.Get("Uint8Array").New(len(list) * 4)
	js.CopyBytesToJS(data, unsafe.Slice((*byte)(unsafe.Pointer(&list[0])), len(list)*4))
	b := s.ctx.Call("createBuffer", 1, len(list), synth.Rate)
	b.Call("copyToChannel", window.Get("Float32Array").New(data.Get("buffer")), 0)
	s.ready[name] = b
	delete(s.raw, name)
	return b
}

// play makes a sound. Side is -1 for the left and 1 for the right.
func (s *speaker) play(name string, loud, side float64) {
	if !s.ctx.Truthy() || s.Loud == 0 {
		return
	}
	now := s.ctx.Get("currentTime").Float()
	if now-s.last[name] < 0.03 {
		return
	}
	s.last[name] = now
	b := s.buffer(name)
	if !b.Truthy() {
		return
	}
	src, g, p := s.ctx.Call("createBufferSource"), s.ctx.Call("createGain"), s.ctx.Call("createStereoPanner")
	src.Set("buffer", b)
	src.Get("playbackRate").Set("value", 0.95+0.1*math.Abs(math.Sin(now*77)))
	g.Get("gain").Set("value", loud)
	p.Get("pan").Set("value", vec.Clamp(side, -1, 1))
	src.Call("connect", g)
	g.Call("connect", p)
	p.Call("connect", s.loud)
	src.Call("start")
}

// sing changes the music.
func (s *speaker) sing(name string) {
	if s.song != name {
		s.song = name
		s.start()
	}
}

func (s *speaker) start() {
	if !s.ctx.Truthy() {
		return
	}
	b := s.buffer("song " + s.song)
	if !b.Truthy() {
		return // not written yet: it starts as soon as it is
	}
	if s.playing.Truthy() {
		s.playing.Call("stop")
	}
	s.playing = s.ctx.Call("createBufferSource")
	s.playing.Set("buffer", b)
	s.playing.Set("loop", true)
	s.playing.Call("connect", s.music)
	s.playing.Call("start")
}
