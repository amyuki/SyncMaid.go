package theme

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// MotionSpec centralizes restrained Swiss-precision micro-transitions across all UI layers.
// MyGo automatically suppresses movement and preserves only safe opacity/color fades when
// the OS accessibility setting asks for reduced motion.
type MotionSpec struct {
	ColorHover    ui.ElementTransition
	PanelCollapse ui.ElementTransition
	SplitSide     ui.ElementTransition
	SplitBottom   ui.ElementTransition
	OverlayFade   ui.ElementTransition
	BackdropFade  ui.ElementTransition
	PopoverFade   ui.ElementTransition
}

// SwissMotion returns the crisp, architectural transition presets (100ms–180ms, EaseOut).
func SwissMotion() MotionSpec {
	return MotionSpec{
		ColorHover: ui.ElementTransition{
			Duration: 120 * time.Millisecond,
			Ease:     ui.EaseOut,
			Colors:   true,
		},
		PanelCollapse: ui.ElementTransition{
			Duration:     180 * time.Millisecond,
			ExitDuration: 140 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Collapse: true, Y: -4, Opacity: 0},
			Exit:         &ui.Motion{Collapse: true, Y: -4, Opacity: 0},
		},
		SplitSide: ui.ElementTransition{
			Duration:     180 * time.Millisecond,
			ExitDuration: 140 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Collapse: true, X: 16, Opacity: 0},
			Exit:         &ui.Motion{Collapse: true, X: 16, Opacity: 0},
		},
		SplitBottom: ui.ElementTransition{
			Duration:     180 * time.Millisecond,
			ExitDuration: 140 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Collapse: true, Y: 16, Opacity: 0},
			Exit:         &ui.Motion{Collapse: true, Y: 16, Opacity: 0},
		},
		OverlayFade: ui.ElementTransition{
			Duration:     150 * time.Millisecond,
			ExitDuration: 110 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Y: 6, Opacity: 0},
			Exit:         &ui.Motion{Y: 4, Opacity: 0},
		},
		BackdropFade: ui.ElementTransition{
			Duration:     150 * time.Millisecond,
			ExitDuration: 110 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Opacity: 0},
			Exit:         &ui.Motion{Opacity: 0},
		},
		PopoverFade: ui.ElementTransition{
			Duration:     130 * time.Millisecond,
			ExitDuration: 100 * time.Millisecond,
			Ease:         ui.EaseOut,
			Enter:        &ui.Motion{Y: -4, Opacity: 0, Flip: true},
			Exit:         &ui.Motion{Y: -4, Opacity: 0, Flip: true},
		},
	}
}
