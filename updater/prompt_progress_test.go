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
// mirrors Sparkle's native indeterminate progress: a fading-tail capsule
// sweeps one way while its mirrored partner waits offscreen, then they trade
// places across the whole track.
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
			bar := app.Find("updater.progress.bar")
			if w := bar.Children[0].Children[0].Frame.Size.Width; math.Abs(float64(w-trackWidth)) > 0.5 {
				t.Fatalf("indeterminate indicator width = %v, want the full track %v", w, trackWidth)
			}
			forward := app.Find("updater.progress.comet.forward")
			backward := app.Find("updater.progress.comet.backward")
			if forward == nil || backward == nil {
				t.Fatalf("missing comet layers: forward=%v backward=%v", forward != nil, backward != nil)
			}
			wantComet := trackWidth * promptCometShare
			for name, layer := range map[string]*nsgotest.View{"forward": forward, "backward": backward} {
				if math.Abs(float64(layer.Frame.Size.Width-wantComet)) > 0.5 {
					t.Fatalf("%s comet width = %v, want %v", name, layer.Frame.Size.Width, wantComet)
				}
			}
			assertCometGradient(t, forward, true)
			assertCometGradient(t, backward, false)

			startForward, startBackward := forward.Animated.TranslateX, backward.Animated.TranslateX
			app.FastForward(350 * time.Millisecond)
			forwardX, backwardX := forward.Animated.TranslateX, backward.Animated.TranslateX
			if rtl {
				if backwardX >= startBackward-40 {
					t.Fatalf("RTL backward sweep moved from %v to %v, want it to move left", startBackward, backwardX)
				}
				if math.Abs(float64(forwardX-startForward)) > 1 {
					t.Fatalf("RTL forward comet moved from %v to %v while it should wait offscreen", startForward, forwardX)
				}
			} else {
				if forwardX <= startForward+40 {
					t.Fatalf("LTR forward sweep moved from %v to %v, want it to move right", startForward, forwardX)
				}
				if math.Abs(float64(backwardX-startBackward)) > 1 {
					t.Fatalf("LTR backward comet moved from %v to %v while it should wait offscreen", startBackward, backwardX)
				}
			}

			// Once the first sweep ends, the mirrored comet takes its turn.
			app.FastForward(promptCometSweep)
			forwardX, backwardX = forward.Animated.TranslateX, backward.Animated.TranslateX
			if rtl {
				if forwardX <= startForward+40 {
					t.Fatalf("RTL forward sweep moved from %v to %v, want it to move right", startForward, forwardX)
				}
				if math.Abs(float64(backwardX-(-wantComet))) > 1 {
					t.Fatalf("RTL backward comet ended at %v, want it parked offscreen at %v", backwardX, -wantComet)
				}
			} else {
				if backwardX >= startBackward-40 {
					t.Fatalf("LTR backward sweep moved from %v to %v, want it to move left", startBackward, backwardX)
				}
				if math.Abs(float64(forwardX-trackWidth)) > 1 {
					t.Fatalf("LTR forward comet ended at %v, want it parked offscreen at %v", forwardX, trackWidth)
				}
			}
		})
	}
}

// assertCometGradient checks the comet fades behind its leading edge: the
// rightward sweep starts transparent on the left and ends solid on the right,
// and the leftward sweep the other way around.
func assertCometGradient(t *testing.T, comet *nsgotest.View, rightward bool) {
	t.Helper()
	if comet.Style.Effects == nil || len(comet.Style.Effects.Gradients) != 1 {
		t.Fatalf("comet effects = %+v, want one gradient", comet.Style.Effects)
	}
	paint := comet.Style.Effects.Gradients[0]
	if len(paint.Stops) < 2 || !(paint.X0 < paint.X1) {
		t.Fatalf("comet gradient = %+v, want a left-to-right gradient with stops", paint)
	}
	firstAlpha, lastAlpha := paint.Stops[0].Color&0xff, paint.Stops[len(paint.Stops)-1].Color&0xff
	if rightward {
		if firstAlpha > 8 || lastAlpha < 247 {
			t.Fatalf("rightward comet alpha = %d→%d, want transparent→opaque", firstAlpha, lastAlpha)
		}
	} else {
		if firstAlpha < 247 || lastAlpha > 8 {
			t.Fatalf("leftward comet alpha = %d→%d, want opaque→transparent", firstAlpha, lastAlpha)
		}
	}
}

// TestPromptProgressStopsCometsWhenDeterminate checks the indeterminate
// sweep is removed once the total is known, so a download never keeps the
// animation layers running behind a determinate fill.
func TestPromptProgressStopsCometsWhenDeterminate(t *testing.T) {
	var indeterminate *core.Signal[bool]
	var value *core.Signal[float32]
	const trackWidth core.Points = 400
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		indeterminate = core.NewSignal(cx, true)
		value = core.NewSignal(cx, float32(0))
		return core.View{Style: core.Style{Width: core.Pt(trackWidth)}, Children: []core.Node{
			promptProgressBar{
				indeterminate: func() bool { return indeterminate.Get() },
				value:         func() float32 { return value.Get() },
				label:         "Downloading",
			}.render(cx),
		}}
	})
	if !app.Exists("updater.progress.comet.forward") {
		t.Fatal("indeterminate bar has no comet layer")
	}
	app.Post(func() {
		indeterminate.Set(false)
		value.Set(45)
	})
	app.WaitUntil(time.Second, func() bool { return !app.Exists("updater.progress.comet.forward") })
	indicator := app.Find("updater.progress.bar").Children[0].Children[0]
	if w := indicator.Frame.Size.Width; math.Abs(float64(w-trackWidth*0.45)) > 0.5 {
		t.Fatalf("determinate indicator width = %v, want 45%% of %v", w, trackWidth)
	}
	if indicator.Style.Background == 0 {
		t.Fatal("determinate indicator has no fill")
	}
}

// TestPromptProgressDeterminateIsSolid checks a download with a known total
// paints a solid accent fill like Sparkle's native progress bar: no leading
// gradient, muted fill or zero-width edge in either writing direction.
func TestPromptProgressDeterminateIsSolid(t *testing.T) {
	for _, tc := range []struct {
		name  string
		rtl   bool
		value float32
	}{
		{name: "ltr_short", value: 5},
		{name: "ltr_middle", value: 45},
		{name: "ltr_full", value: 100},
		{name: "rtl_middle", rtl: true, value: 45},
		{name: "rtl_full", rtl: true, value: 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const trackWidth core.Points = 400
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return core.View{Style: core.Style{Width: core.Pt(trackWidth)}, Children: []core.Node{
					promptProgressBar{
						indeterminate: func() bool { return false },
						value:         func() float32 { return tc.value },
						label:         "Downloading",
					}.render(cx),
				}}
			}, nsgotest.Environment(core.Environment{OS: core.OSLinux, RTL: tc.rtl}))
			indicator := app.Find("updater.progress.bar").Children[0].Children[0]
			wantWidth := trackWidth * core.Points(tc.value) / 100
			if math.Abs(float64(indicator.Frame.Size.Width-wantWidth)) > 0.5 {
				t.Fatalf("indicator width = %v, want %v", indicator.Frame.Size.Width, wantWidth)
			}
			if tc.rtl {
				if x := indicator.Frame.Origin.X; math.Abs(float64(x-(trackWidth-wantWidth))) > 0.5 {
					t.Fatalf("RTL indicator x = %v, want %v", x, trackWidth-wantWidth)
				}
			}
			if alpha := indicator.Style.Background & 0xff; alpha != 0xff {
				t.Fatalf("determinate fill = %#x with alpha %d, want an opaque accent fill", indicator.Style.Background, alpha)
			}
			if indicator.Style.Effects != nil && len(indicator.Style.Effects.Gradients) != 0 {
				t.Fatalf("determinate indicator has gradients %+v, want a solid fill", indicator.Style.Effects.Gradients)
			}
		})
	}
}

// TestPromptProgressDeterminateTracksValue checks the solid fill grows with
// the download value instead of relying on a moving gradient tip.
func TestPromptProgressDeterminateTracksValue(t *testing.T) {
	var value *core.Signal[float32]
	const trackWidth core.Points = 400
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, float32(45))
		return core.View{Style: core.Style{Width: core.Pt(trackWidth)}, Children: []core.Node{
			promptProgressBar{
				indeterminate: func() bool { return false },
				value:         func() float32 { return value.Get() },
				label:         "Downloading",
			}.render(cx),
		}}
	})
	app.Post(func() { value.Set(80) })
	app.WaitUntil(time.Second, func() bool {
		ind := app.Find("updater.progress.bar").Children[0].Children[0]
		return math.Abs(float64(ind.Frame.Size.Width-trackWidth*0.8)) <= 0.5
	})
	indicator := app.Find("updater.progress.bar").Children[0].Children[0]
	if alpha := indicator.Style.Background & 0xff; alpha != 0xff {
		t.Fatalf("updated fill = %#x with alpha %d, want an opaque accent fill", indicator.Style.Background, alpha)
	}
	if indicator.Style.Effects != nil && len(indicator.Style.Effects.Gradients) != 0 {
		t.Fatalf("updated indicator has gradients %+v, want a solid fill", indicator.Style.Effects.Gradients)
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
	comet := func() *nsgotest.View {
		return win.Find("id:updater.progress.comet.forward")
	}
	start := comet().Animated.TranslateX
	app.FastForward(350 * time.Millisecond)
	moved := comet().Animated.TranslateX
	if moved <= start+40 {
		t.Fatalf("Checking window sweep moved from %v to %v, want it to move right", start, moved)
	}
}
