package art

import "testing"

// Every side of every shape has to face outwards, or it cannot be seen.
func TestSidesFaceOut(t *testing.T) {
	for _, s := range Styles {
		for _, fine := range []bool{false, true} {
			for i, m := range s.Shapes(fine) {
				if k := Mesh(i); k == Blade || k == Glow || k == Ring {
					continue
				}
				at := func(i uint16) V {
					return v(float64(m.Corners[int(i)*9]), float64(m.Corners[int(i)*9+1]), float64(m.Corners[int(i)*9+2]))
				}
				for f := 0; f < len(m.Faces); f += 3 {
					a, b, c := at(m.Faces[f]), at(m.Faces[f+1]), at(m.Faces[f+2])
					if out := b.Sub(a).Cross(c.Sub(a)); out.Len() > 1e-9 && out.Dot(a.Add(b).Add(c)) < 0 {
						t.Fatalf("%s: side %d of shape %d faces inwards", s.Name, f/3, i)
					}
				}
			}
		}
	}
}
