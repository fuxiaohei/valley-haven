package character

import (
	"math"
	"testing"
	"valleyhaven/internal/animation"
)

// Test the rendered boot mesh rather than the shin joint: the toe projects
// forward and can be underground while both knees remain above the ground.
func TestResidentBootContact(t *testing.T) {
	for _, m := range ResidentVariants() {
		for _, id := range m.ClipOrder {
			clip := m.Clips[id]
			turns := []float32{0}
			if clip.RootSpeed > 0 && clip.Loop {
				turns = append(turns, math.Pi)
			}
			for _, turn := range turns {
				for i := 0; i <= 32; i++ {
					pose := m.PoseOnArc(id, clip.Duration*float32(i)/32, turn)
					for _, leg := range []animation.PartID{PartShinL, PartShinR} {
						part, _ := m.Part(leg)
						tr := pose.Actor[leg]
						rot := eulerMatrix(tr.Rot)
						for _, v := range part.Mesh.Vertices {
							if y := tr.Pos.Y + rot.mulVec(animation.V(v.Pos.X, v.Pos.Y, v.Pos.Z)).Y; y < -.0001 {
								t.Fatalf("%s %s %s at %.3f: sole y %.4f", m.ID, id, leg, pose.Time, y)
							}
						}
						if length := pose.Parts[leg].Pos.Length(); length > -part.Rest.Pos.Y*1.14 {
							t.Fatalf("%s %s %s at %.3f: knee gap %.3f", m.ID, id, leg, pose.Time, length)
						}
					}
				}
			}
		}
	}
}
