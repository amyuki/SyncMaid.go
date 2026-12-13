package kit

import (
	"testing"

	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

func TestKitControlsHeadless(t *testing.T) {
	lightSharp := theme.NewSpec(false, theme.SwissLight(), theme.SwissSharpGeometry())
	darkModern := theme.NewSpec(true, theme.SwissDark(), theme.ModernSoftGeometry())

	for _, spec := range []*theme.Spec{lightSharp, darkModern} {
		clicked := false
		switched := false
		segIdx := 0
		inputVal := "D:\\Source"

		tester := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(spec.ToMyGoTheme())
			ui.Column(c).Padding(16).Gap(10).Children(func() {
				if Button(c, spec, "Run Task", BtnPrimary).Clicked() {
					clicked = true
				}
				Switch(c, spec, &switched, "Auto Watch")
				Segmented(c, spec, &segIdx, []string{"Sync", "Move"}, false)
				TextInput(c, spec, &inputVal, InputOpts{Mono: true})
				FieldLabel(c, spec, "Threshold", "Mirror Guard", "Confirms mass deletes.")
				RazorProgress(c, spec, 0.5, false)
				MetricGrid(c, spec, []MetricCell{
					{Label: "FILES", Value: "120", Tone: ToneSuccess},
					{Label: "CONFLICTS", Value: "2", Tone: ToneMove},
				})
			})
		}, 800, 600)

		tester.Frame()
		if !tester.HasText("Run Task") || !tester.HasText("FILES") {
			t.Fatalf("expected rendered text in %s/%s", spec.Colors.Name, spec.Geometry.Name)
		}
		if err := tester.Click("Run Task"); err != nil {
			t.Fatalf("click Run Task: %v", err)
		}
		if !clicked {
			t.Fatalf("expected Run Task click to register")
		}
		if err := tester.Click("Auto Watch"); err != nil {
			t.Fatalf("click Auto Watch: %v", err)
		}
		if !switched {
			t.Fatalf("expected Auto Watch switch to toggle on")
		}
		if err := tester.Click("Move"); err != nil {
			t.Fatalf("click Move segment: %v", err)
		}
		if segIdx != 1 {
			t.Fatalf("expected segIdx=1 after clicking Move, got %d", segIdx)
		}
		if err := tester.Click("?"); err != nil {
			t.Fatalf("click HelpPopover: %v", err)
		}
		tester.Frame()
		if !tester.HasText("Confirms mass deletes.") {
			t.Fatalf("expected HelpPopover body after clicking '?'")
		}
	}
}

func TestIndeterminateBarSpanClampedToTrack(t *testing.T) {
	const trackX = float32(24)
	const trackW = float32(420)
	for step := 0; step <= 100; step++ {
		phase := float32(step) / 100.0
		x, w := indeterminateBarSpan(trackX, trackW, phase)
		if w < 0 {
			t.Fatalf("phase %.2f produced negative width %.2f", phase, w)
		}
		if x < trackX {
			t.Fatalf("phase %.2f overflowed left bound: x=%.2f < trackX=%.2f", phase, x, trackX)
		}
		if x+w > trackX+trackW+0.001 {
			t.Fatalf("phase %.2f overflowed right bound: x+w=%.2f > %.2f", phase, x+w, trackX+trackW)
		}
	}
}
