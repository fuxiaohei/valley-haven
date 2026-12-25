package render

import "testing"

func TestPostGradeToggleDefaultsOn(t *testing.T) {
	var r Renderer
	if r.postGradeDisabled {
		t.Fatal("zero-value renderer must keep the production post grade enabled")
	}
	r.SetPostGradeEnabled(false)
	if !r.postGradeDisabled {
		t.Fatal("SetPostGradeEnabled(false) did not disable the test grade")
	}
	if r.postAvailable() {
		t.Fatal("postAvailable must be false when the test switch is off")
	}
	r.SetPostGradeEnabled(true)
	if r.postGradeDisabled {
		t.Fatal("SetPostGradeEnabled(true) did not re-enable the grade")
	}
}
