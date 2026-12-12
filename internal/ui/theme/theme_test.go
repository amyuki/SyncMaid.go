package theme

import "testing"

func TestThemePresetsOrthogonal(t *testing.T) {
	lightSharp := NewSpec(false, SwissLight(), SwissSharpGeometry())
	darkSoft := NewSpec(true, SwissDark(), ModernSoftGeometry())

	if lightSharp.Geometry.RadiusMD != 0 || lightSharp.Geometry.UseShadows {
		t.Fatalf("expected sharp 0px geometry without shadows, got %+v", lightSharp.Geometry)
	}
	if darkSoft.Geometry.RadiusMD != 4 || !darkSoft.Geometry.UseShadows {
		t.Fatalf("expected modern 4px geometry with shadows, got %+v", darkSoft.Geometry)
	}

	lt := lightSharp.ToMyGoTheme()
	dt := darkSoft.ToMyGoTheme()
	if lt.Dark || !dt.Dark {
		t.Fatalf("ToMyGoTheme dark flag mismatch: light=%v dark=%v", lt.Dark, dt.Dark)
	}
	if lt.Radius != 0 || dt.Radius != 4 {
		t.Fatalf("ToMyGoTheme radius mismatch: light=%v dark=%v", lt.Radius, dt.Radius)
	}
	if !lt.ScrollbarStyle.Square || dt.ScrollbarStyle.Square {
		t.Fatalf("expected square scrollbar only in sharp geometry")
	}
	if lightSharp.Motion.ColorHover.Duration <= 0 || lightSharp.Motion.PanelCollapse.Duration <= 0 {
		t.Fatalf("expected initialized Swiss motion tokens, got %+v", lightSharp.Motion)
	}
	if lightSharp.Motion.LayoutShift.Duration <= 0 || lightSharp.Motion.PaneSlideLeft.Duration <= 0 {
		t.Fatalf("expected initialized layout/pane motion tokens, got %+v", lightSharp.Motion)
	}
	if lightSharp.Motion.ActiveBarMatch("task-list").Match == nil {
		t.Fatalf("expected matched-geometry key for sidebar active bar")
	}
	if lightSharp.Motion.ViewCrossfade.Duration <= 0 {
		t.Fatalf("expected initialized ViewCrossfade transition, got %+v", lightSharp.Motion.ViewCrossfade)
	}
}
