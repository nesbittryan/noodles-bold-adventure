package art

import "testing"

func TestSidesFaceOut(t *testing.T) {
	for _, fine := range []bool{false, true} {
		for i, m := range Shapes(fine) {
			switch Mesh(i) {
			case Blade, Glow, Ring:
				continue
			case Blaze, Iris, Slit, Glint, Bib: // these are only a front
				for f := 0; f < len(m.Faces); f += 3 {
					a, b, c := m.at(m.Faces[f]), m.at(m.Faces[f+1]), m.at(m.Faces[f+2])
					if n := b.Sub(a).Cross(c.Sub(a)); n.Z > 1e-9 {
						t.Errorf("side %d of patch %d faces inwards", f/3, i)
					}
				}
				if fine && len(m.Faces) == 0 {
					t.Errorf("patch %d is empty", i)
				}
				continue
			}
			mid, n, edges := V{}, len(m.Corners)/9, map[[2]uint16]int{}
			for k := range n {
				mid = mid.Add(m.at(uint16(k)).Mul(1 / float64(n)))
			}
			for f := 0; f < len(m.Faces); f += 3 {
				a, b, c := m.at(m.Faces[f]), m.at(m.Faces[f+1]), m.at(m.Faces[f+2])
				if out := b.Sub(a).Cross(c.Sub(a)); out.Len() > 1e-9 && out.Dot(a.Sub(mid)) < 0 {
					t.Errorf("side %d of shape %d faces inwards", f/3, i)
				}
				for k := range 3 {
					edges[[2]uint16{m.Faces[f+k], m.Faces[f+(k+1)%3]}]++
				}
			}
			for e, k := range edges { // there are no holes, and nothing is there twice
				if k != 1 || edges[[2]uint16{e[1], e[0]}] != 1 {
					t.Errorf("shape %d is not closed at %v", i, e)
				}
			}
		}
	}
}
