package theme

// SwissSharpGeometry returns strict 0px sharp-corner Swiss grid metrics with flat 1px structural borders.
func SwissSharpGeometry() GeometrySpec {
	return GeometrySpec{
		Name:            "Swiss 0px",
		RadiusSM:        0,
		RadiusMD:        0,
		RadiusLG:        0,
		RadiusPill:      0,
		BorderWidth:     1,
		ActiveBarWidth:  3,
		ControlHeight:   30,
		ControlHeightSM: 26,
		RailWidth:       52,
		TaskListWidth:   264,
		TitleBarH:       36,
		UseShadows:      false,
	}
}

// ModernSoftGeometry returns subtle 3px/4px/6px modern utility radii with soft overlay elevation.
func ModernSoftGeometry() GeometrySpec {
	return GeometrySpec{
		Name:            "Modern 4px",
		RadiusSM:        3,
		RadiusMD:        4,
		RadiusLG:        6,
		RadiusPill:      999,
		BorderWidth:     1,
		ActiveBarWidth:  3,
		ControlHeight:   30,
		ControlHeightSM: 26,
		RailWidth:       52,
		TaskListWidth:   264,
		TitleBarH:       36,
		UseShadows:      true,
	}
}
