package theme

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type activeBarMatchKey struct {
	scope string
}

// MotionSpec centralizes restrained Swiss-precision micro-transitions across all UI layers.
// MyGo automatically suppresses movement and preserves only safe opacity/color fades when
// the OS accessibility setting asks for reduced motion.
type MotionSpec struct {
	ColorHover    ui.ElementTransition
	PanelCollapse ui.ElementTransition
	LayoutShift   ui.ElementTransition
	PaneSlideLeft ui.ElementTransition
	PaneGlide     ui.ElementTransition
	SplitSide     ui.ElementTransition
	SplitBottom   ui.ElementTransition
	OverlayFade   ui.ElementTransition
	BackdropFade  ui.ElementTransition
	PopoverFade   ui.ElementTransition
	ViewCrossfade ui.ElementTransition
}

// SwissMotion returns smooth, visually readable architectural transition presets (160ms–320ms, EaseOut).
func SwissMotion() MotionSpec {
	return MotionSpec{
		ViewCrossfade: ui.ElementTransition{
			Duration:     150 * time.Millisecond,
			ExitDuration: 100 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Y: 4, Opacity: 0},
			Exit:         &ui.Motion{Opacity: 0},
		},
		ColorHover: ui.ElementTransition{
			Duration: 160 * time.Millisecond,
			Ease:     ui.EaseOut,
			Colors:   true,
		},
		PanelCollapse: ui.ElementTransition{
			Duration:     280 * time.Millisecond,
			ExitDuration: 240 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Collapse: true, Y: -6, Opacity: 0},
			Exit:         &ui.Motion{Collapse: true, Y: -6, Opacity: 0},
		},
		LayoutShift: ui.ElementTransition{
			Duration: 280 * time.Millisecond,
			Ease:     ui.EaseOut,
			Position: true,
			Size:     true,
		},
		PaneSlideLeft: ui.ElementTransition{
			Duration:     320 * time.Millisecond,
			ExitDuration: 280 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Collapse: true, XPercent: -100, Opacity: 0},
			Exit:         &ui.Motion{Collapse: true, XPercent: -100, Opacity: 0},
		},
		PaneGlide: ui.ElementTransition{
			Duration: 320 * time.Millisecond,
			Ease:     ui.EaseOut,
			Position: true,
			Size:     true,
		},
		SplitSide: ui.ElementTransition{
			Duration:     320 * time.Millisecond,
			ExitDuration: 280 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Collapse: true, XPercent: 100, Opacity: 0},
			Exit:         &ui.Motion{Collapse: true, XPercent: 100, Opacity: 0},
		},
		SplitBottom: ui.ElementTransition{
			Duration:     320 * time.Millisecond,
			ExitDuration: 280 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Collapse: true, YPercent: 100, Opacity: 0},
			Exit:         &ui.Motion{Collapse: true, YPercent: 100, Opacity: 0},
		},
		OverlayFade: ui.ElementTransition{
			Duration:     220 * time.Millisecond,
			ExitDuration: 180 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Y: 6, Opacity: 0},
			Exit:         &ui.Motion{Y: 4, Opacity: 0},
		},
		BackdropFade: ui.ElementTransition{
			Duration:     220 * time.Millisecond,
			ExitDuration: 180 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Opacity: 0},
			Exit:         &ui.Motion{Opacity: 0},
		},
		PopoverFade: ui.ElementTransition{
			Duration:     200 * time.Millisecond,
			ExitDuration: 160 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Y: -4, Opacity: 0, Flip: true},
			Exit:         &ui.Motion{Y: -4, Opacity: 0, Flip: true},
		},
	}
}

// ActiveBarMatch returns a critically-damped matched-geometry spring transition (fast launch,
// smooth deceleration, zero overshoot) scoped to a single sidebar list container.
func (m MotionSpec) ActiveBarMatch(scope string) ui.ElementTransition {
	return ui.ElementTransition{
		Animation: &ui.Animation{
			Spring: ui.SpringOptions{
				Duration: 160 * time.Millisecond,
				Bounce:   0,
			},
		},
		Match: activeBarMatchKey{scope: scope},
	}
}
