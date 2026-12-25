package buildmesh

// FacadeStyle selects the cottage wall material set. The zero value is the
// recommended 0.1.8 scheme (local cream plaster with exposed timber framing).
type FacadeStyle int

const (
	FacadePlaster FacadeStyle = iota
	FacadeOriginal
	FacadePaleWood
)

// RoofStyle selects the thatch subdivision set. The zero value is the 0.1.8
// reduced but layered roof; RoofOriginal keeps the 0.1.7 counts for review
// comparisons.
type RoofStyle int

const (
	RoofLayered RoofStyle = iota
	RoofOriginal
)

// FenceStyle selects the yard/field fence construction. The zero value is the
// lighter single-rail fence with wider post spacing; FenceOriginal keeps the
// 0.1.7 two-rail dense posts for review comparisons.
type FenceStyle int

const (
	FenceLight FenceStyle = iota
	FenceOriginal
)

// YardStyle bundles the reviewable 0.1.8 style choices. The zero value is the
// production default: plaster facade, reduced layered thatch and light fence.
// A zero-value Renderer therefore stays on the production presentation
// without an extra initialization step.
type YardStyle struct {
	Facade FacadeStyle
	Roof   RoofStyle
	Fence  FenceStyle
}

// DefaultYardStyle is the production 0.1.8 presentation.
func DefaultYardStyle() YardStyle { return YardStyle{} }

// OriginalYardStyle reproduces the 0.1.7 wall, roof and fence presentation.
func OriginalYardStyle() YardStyle {
	return YardStyle{Facade: FacadeOriginal, Roof: RoofOriginal, Fence: FenceOriginal}
}
