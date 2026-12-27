//go:build !nsgo_steam

package updater

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestPromptProgressSweepsIndeterminate checks that an unknown-extent bar
// shows a moving segment across the whole track rather than an empty bar or
// a segment that slides out of sight.
func TestPromptProgressSweepsIndeterminate(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		name := "ltr"
		if rtl {
			name = "rtl"
		}
		t.Run(name, func(t *testing.T) {
			const trackWidth core.Points = 400
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return core.View{Style: core.Style{Width: core.Pt(trackWidth)}, Children: []core.Node{
					promptProgressBar{indeterminate: func() bool { return true }, value: func() float32 { return 0 }, label: "Checking"}.render(cx),
				}}
			}, nsgotest.Environment(core.Environment{OS: core.OSLinux, RTL: rtl}))
			bar := func() *nsgotest.View { return app.Find("updater.progress.bar") }
			x := func() core.Points {
				indicator := bar().Children[0].Children[0]
				if math.Abs(float64(indicator.Frame.Size.Width-trackWidth*0.3)) > 0.5 {
					t.Fatalf("indicator width = %v, want 30%% of the track", indicator.Frame.Size.Width)
				}
				return indicator.Animated.TranslateX
			}
			start := x()
			app.FastForward(350 * time.Millisecond)
			moved := x()
			if rtl {
				if moved >= start-40 {
					t.Fatalf("RTL sweep moved from %v to %v, want it to move left", start, moved)
				}
			} else if moved <= start+40 {
				t.Fatalf("LTR sweep moved from %v to %v, want it to move right", start, moved)
			}
			app.FastForward(1050 * time.Millisecond)
			if end := x(); end < -trackWidth*0.3-1 || end > trackWidth+1 {
				t.Fatalf("sweep left the track at %v (track %v)", end, trackWidth)
			}
		})
	}
}

// TestPromptProgressStillUnderReduceMotion checks the reduced-motion bar is
// visible as a full pulsing track instead of moving.
func TestPromptProgressStillUnderReduceMotion(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(300)}, Children: []core.Node{
			promptProgressBar{indeterminate: func() bool { return true }, value: func() float32 { return 0 }, label: "Checking"}.render(cx),
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSLinux, ReduceMotion: true}))
	bar := app.Find("updater.progress.bar")
	indicator := bar.Children[0].Children[0]
	if indicator.Frame.Size.Width != 300 {
		t.Fatalf("reduced-motion indicator width = %v, want the full track", indicator.Frame.Size.Width)
	}
	if indicator.Style.Animation.Keyframes != core.KeyframesPulse {
		t.Fatalf("reduced-motion indicator animation = %+v, want a pulse", indicator.Style.Animation)
	}
}

// TestUpdateWindowCheckingProgressAnimates mounts the real Checking window:
// its progress animation must run on the window's tree, not on the app root's
// tree, where an animated value the window draws never advances.
func TestUpdateWindowCheckingProgressAnimates(t *testing.T) {
	var root *core.Scope
	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		root = cx
		desktop.SetShutdownMode(cx, desktop.ShutdownOnExplicit)
	}, nsgotest.Environment(core.Environment{OS: core.OSLinux}),
		nsgotest.UpdaterState(core.UpdaterState{Managed: core.UpdaterSelf, AutomaticChecks: true}))
	app.Post(func() { openCheckingPrompt(root) })
	app.WaitUntil(3*time.Second, func() bool { return len(app.Surfaces()) > 0 })
	win := app.Surface("title:Software Update")
	app.WaitUntil(3*time.Second, func() bool { return win.Exists("id:updater.progress.bar") })
	indicator := func() *nsgotest.View {
		return win.Find("id:updater.progress.bar").Children[0].Children[0]
	}
	start := indicator().Animated.TranslateX
	app.FastForward(350 * time.Millisecond)
	moved := indicator().Animated.TranslateX
	if moved <= start+40 {
		t.Fatalf("Checking window sweep moved from %v to %v, want it to move right", start, moved)
	}
}
