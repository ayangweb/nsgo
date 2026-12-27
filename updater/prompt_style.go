//go:build !nsgo_steam

package updater

import (
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
)

// The update window's own desktop control looks, kept here instead of
// through ui: updater is linked into every app's update schedule, so it
// must not pull ui's optional canvas, native and selection features into
// an app that never shows these controls.

const (
	promptRadiusSmall   core.Points = 4
	promptRadiusControl core.Points = 8
	promptRadiusFull    core.Points = 9999
	promptIconSize      core.Points = 16
	promptButtonHeight  core.Points = 28
)

var (
	promptTypeCaption = core.Style{FontSize: 12, LineHeight: 16}
	promptTypeBody    = core.Style{FontSize: 13, LineHeight: 18}
	promptTypeLabel   = core.Style{FontSize: 13, LineHeight: 18, FontWeight: core.FontWeightMedium}
	promptTypeTitle   = core.Style{FontSize: 15, LineHeight: 20, FontWeight: core.FontWeightSemibold}
	promptTypeHeading = core.Style{FontSize: 20, LineHeight: 26, FontWeight: core.FontWeightSemibold}
	promptTypeCode    = core.Style{FontSize: 12, LineHeight: 18, FontFamily: core.FontMonospace}
	promptTransition  = core.Transition{Duration: 120 * time.Millisecond, Easing: core.EaseOut, Properties: core.TransitionBackground | core.TransitionBorder}
	promptFocusRing   = &core.Style{OutlineWidth: 2, OutlineColor: core.ColorFocus, OutlineOffset: 2}
)

func promptButton(label string, primary bool, testID string, disabled, autoFocus bool, onPress func()) base.Button {
	fg := core.ColorText
	rest, hover, pressed := core.ColorText.Faded(0.08), core.ColorText.Faded(0.12), core.ColorText.Faded(0.18)
	if primary {
		fg = core.ColorAccentText
		rest, hover, pressed = core.ColorAccent, core.ColorAccentHover, core.ColorAccentPressed
	}
	face := core.Style{
		Direction:      core.Row,
		AlignItems:     core.AlignCenter,
		JustifyContent: core.JustifyCenter,
		Gap:            6,
		FlexGrow:       1,
		FlexShrink:     core.Shrink(1),
		MinHeight:      core.Pt(0),
		Height:         core.Pt(promptButtonHeight),
		Padding:        core.Symmetric(0, 14),
		CornerRadius:   promptRadiusControl,
		BorderCurve:    core.BorderCurveContinuous,
		Background:     rest,
		Transition:     promptTransition,
		GroupStyle: &core.GroupStyle{
			Hover:  &core.Style{Background: hover},
			Active: &core.Style{Background: pressed},
		},
	}
	press := func(core.PressEvent) {}
	if onPress != nil && !disabled {
		press = func(core.PressEvent) { onPress() }
	}
	b := base.Button{
		OnPress:   press,
		AutoFocus: autoFocus,
		Label:     label,
		TestID:    testID,
		Style: core.Style{
			Group:        "button",
			MinWidth:     core.Pt(84),
			Height:       core.Pt(promptButtonHeight),
			FlexShrink:   core.NoShrink,
			CornerRadius: promptRadiusControl,
			FocusVisible: promptFocusRing,
			Disabled:     &core.Style{Opacity: core.Alpha(0.4)},
		},
		Children: []core.Node{
			core.View{Style: face, Children: []core.Node{
				core.Text{Content: label, MaxLines: 1, Style: promptTypeBody.Merge(core.Style{Color: fg, FontWeight: core.FontWeightMedium})},
			}},
		},
	}
	if disabled {
		b.Disabled = func() bool { return true }
	}
	return b
}

func promptCheckbox(text, testID string, checked func() bool, onChange func(bool)) core.Node {
	box := core.Style{
		Width:          core.Pt(promptIconSize),
		Height:         core.Pt(promptIconSize),
		FlexShrink:     core.NoShrink,
		CornerRadius:   promptRadiusSmall,
		BorderWidth:    1,
		BorderColor:    core.ColorBorder,
		Background:     core.ColorBackground,
		AlignItems:     core.AlignCenter,
		JustifyContent: core.JustifyCenter,
		Transition:     promptTransition,
		GroupStyle:     &core.GroupStyle{Hover: &core.Style{BorderColor: core.ColorTextMuted}},
		Checked:        &core.Style{Background: core.ColorAccent, BorderColor: core.ColorAccent},
		Disabled:       &core.Style{Opacity: core.Alpha(0.45)},
	}
	return base.Checkbox{
		TestID:         testID,
		Label:          text,
		Checked:        checked,
		OnChange:       onChange,
		Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FocusVisible: promptFocusRing},
		IndicatorStyle: box,
		Indicator: core.Show{
			When: checked,
			Then: func(*core.Scope) core.Node {
				return core.Text{Content: "✓", Style: core.Style{FontSize: 11, LineHeight: 14, FontWeight: core.FontWeightSemibold, Color: core.ColorAccentText}}
			},
		},
		Children: []core.Node{
			core.Text{Content: text, Style: promptTypeBody.Merge(core.Style{Color: core.ColorText})},
		},
	}
}

func promptProgress(cx *core.Scope, indeterminate func() bool, value func() float32, label string) core.Node {
	return promptProgressBar{indeterminate: indeterminate, value: value, label: label}.render(cx)
}

// promptProgressBar draws base.Progress with the look of a compact desktop
// progress bar. While its extent is unknown it follows Sparkle's native
// indeterminate NSProgressIndicator: a capsule with a solid leading edge and
// a fading trailing gradient sweeping back and forth across the track. Once
// the extent is known, the downloaded share is a solid accent fill with a
// soft sheen sweeping across the filled portion while the download runs.
type promptProgressBar struct {
	indeterminate func() bool
	value         func() float32
	label         string
}

const (
	promptProgressHeight core.Points = 6
	// promptCometShare is the fraction of the track the moving capsule spans;
	// promptCometFadeShare is its transparent tail, leaving the leading half
	// solid as AppKit's bar progress indicator draws it.
	promptCometShare     = 0.58
	promptCometFadeShare = 0.52
	promptCometSweep     = 950 * time.Millisecond
	// promptSheenShare is the fraction of the filled share the soft highlight
	// band spans; promptSheenSweep is the time it takes to cross that share.
	promptSheenShare = 0.6
	promptSheenSweep = 1600 * time.Millisecond
)

func (p promptProgressBar) render(cx *core.Scope) core.Node {
	env := cx.Env()
	still := core.Untracked(cx, env.ReduceMotion)
	trackWidth := core.NewSignal(cx, core.Points(0))
	accent := core.ColorAccent
	detTransition := core.Transition{Duration: 200 * time.Millisecond, Easing: core.EaseOut, Properties: core.TransitionLayout}
	determinateStyle := func() core.Style {
		return core.Style{
			Height:       core.Pt(promptProgressHeight),
			Position:     core.Relative,
			CornerRadius: promptRadiusFull,
			Background:   accent,
			Transition:   detTransition,
		}
	}
	indicatorStyleFunc := func() core.Style {
		if p.indeterminate == nil || !p.indeterminate() {
			return determinateStyle()
		}
		if still {
			return core.Style{
				Width:        core.Pct(100),
				Height:       core.Pt(promptProgressHeight),
				Position:     core.Relative,
				CornerRadius: promptRadiusFull,
				Background:   accent,
				Animation:    core.KeyframeAnimation{Keyframes: core.KeyframesPulse},
			}
		}
		return core.Style{
			Width:    core.Pct(100),
			Height:   core.Pt(promptProgressHeight),
			Position: core.Relative,
		}
	}
	var children []core.Node
	if p.indeterminate != nil && !still {
		children = append(children, core.Show{
			When: p.indeterminate,
			Then: func(scope *core.Scope) core.Node {
				return promptCometTrack(scope, trackWidth, env.RTL(), accent)
			},
		})
	}
	if !still {
		children = append(children, core.Show{
			When: func() bool { return promptSheenActive(p.indeterminate, p.value) },
			Then: func(scope *core.Scope) core.Node {
				return promptSheenClip(scope, p.value, env.RTL())
			},
		})
	}
	return base.Progress{
		Value:              p.value,
		Indeterminate:      p.indeterminate,
		Label:              p.label,
		TestID:             "updater.progress.bar",
		Style:              core.Style{Width: core.Pct(100), Position: core.Relative},
		OnLayout:           func(b core.Bounds) { trackWidth.Set(b.Size.Width) },
		TrackStyle:         core.Style{Height: core.Pt(promptProgressHeight), CornerRadius: promptRadiusFull, Background: core.ColorText.Faded(0.12), Overflow: core.Hidden},
		IndicatorStyleFunc: indicatorStyleFunc,
		Children:           children,
	}
}

// promptCometTrack overlays the two mirrored sweeps of the indeterminate bar.
// They start together on a 2×sweep cycle: the first crosses the track while
// the second waits offscreen, then they trade places. Each capsule moves only
// by a compositor transform over a static gradient, so the animation does not
// repaint the window or run blur filters every frame.
func promptCometTrack(cx *core.Scope, trackWidth *core.Signal[core.Points], rtl bool, accent core.Color) core.Node {
	first, second := true, false
	if rtl {
		first, second = second, first
	}
	return core.View{
		Style: core.Style{
			Position:     core.Absolute,
			Left:         core.Pt(0),
			Top:          core.Pt(0),
			Width:        core.Pct(100),
			Height:       core.Pt(promptProgressHeight),
			CornerRadius: promptRadiusFull,
			Overflow:     core.Hidden,
		},
		Children: []core.Node{
			promptComet(cx, trackWidth, accent, true, first),
			promptComet(cx, trackWidth, accent, false, second),
		},
	}
}

// promptCometGradient is the gradient profile of the indeterminate sweep.
func promptCometGradient(accent core.Color, rightward bool) core.Gradient {
	tail := accent.Faded(0)
	stops := []core.ColorStop{
		{Color: accent, At: core.Pct(0)},
		{Color: accent, At: core.Pct((1 - promptCometFadeShare) * 100)},
		{Color: tail, At: core.Pct(100)},
	}
	if rightward {
		stops = []core.ColorStop{
			{Color: tail, At: core.Pct(0)},
			{Color: accent, At: core.Pct(promptCometFadeShare * 100)},
			{Color: accent, At: core.Pct(100)},
		}
	}
	return core.Gradient{Kind: core.GradientLinear, Angle: 90, Stops: stops}
}

func promptComet(cx *core.Scope, trackWidth *core.Signal[core.Points], accent core.Color, rightward, sweepFirst bool) core.Node {
	pos := core.NewAnimatedValue(cx, 0)
	step := core.Timing(pos, 1, core.TimingConfig{Duration: promptCometSweep, Easing: core.BezierEasing(core.EaseInOut)})
	hold := core.Delay(promptCometSweep)
	cycle := core.Sequence(step, hold)
	if !sweepFirst {
		cycle = core.Sequence(hold, step)
	}
	cx.StartAnimation(core.Loop(cycle, 0), nil)

	testID := "updater.progress.comet.backward"
	if rightward {
		testID = "updater.progress.comet.forward"
	}
	gradient := promptCometGradient(accent, rightward)
	return core.View{
		TestID: testID,
		Style: core.Style{
			Width:        core.Pct(promptCometShare * 100),
			Height:       core.Pct(100),
			Position:     core.Absolute,
			Left:         core.Pt(0),
			Top:          core.Pt(0),
			CornerRadius: promptRadiusFull,
			Gradients:    []core.Gradient{gradient},
		},
		StyleFunc: func() core.Style {
			w := float64(trackWidth.Get())
			sprite := w * promptCometShare
			from, to := -sprite, w
			if !rightward {
				from, to = w, -sprite
			}
			return core.Style{Animated: &core.AnimatedStyle{TranslateX: core.Interpolate(pos, core.Interpolation{
				Input:  []float64{0, 1},
				Output: []float64{from, to},
			})}}
		},
	}
}

// promptSheenActive reports whether the download bar is actively filling, so
// the highlight only runs while there is progress still to make.
func promptSheenActive(indeterminate func() bool, value func() float32) bool {
	if indeterminate != nil && indeterminate() {
		return false
	}
	percent := promptProgressPercent(value)
	return percent > 0 && percent < 100
}

// promptProgressPercent reads a percentage for the sheen clip, clamping NaN
// and out-of-range values the way base.Progress does.
func promptProgressPercent(value func() float32) float32 {
	if value == nil {
		return 0
	}
	v := value()
	if v != v || v <= 0 {
		return 0
	}
	if v >= 100 {
		return 100
	}
	return v
}

// promptSheenClip clips the highlight to the downloaded share so it never
// crosses the progress boundary or appears over the empty track.
func promptSheenClip(cx *core.Scope, value func() float32, rtl bool) core.Node {
	fillWidth := core.NewSignal(cx, core.Points(0))
	return core.View{
		TestID:        "updater.progress.sheen.clip",
		PointerEvents: core.PointerEventsNone,
		OnLayout:      func(b core.Bounds) { fillWidth.Set(b.Size.Width) },
		StyleFunc: func() core.Style {
			return core.Style{
				Position:     core.Absolute,
				Top:          core.Pt(0),
				Left:         core.Pt(0),
				Width:        core.Pct(promptProgressPercent(value)),
				Height:       core.Pt(promptProgressHeight),
				CornerRadius: promptRadiusFull,
				Overflow:     core.Hidden,
				Transition:   core.Transition{Duration: 200 * time.Millisecond, Easing: core.EaseOut, Properties: core.TransitionLayout},
			}
		},
		Children: []core.Node{promptSheen(cx, fillWidth, rtl)},
	}
}

// promptSheenGradient is a soft, symmetric highlight band that reads as a
// gentle pulse over the solid accent fill without changing its progress edge.
func promptSheenGradient() core.Gradient {
	clear := core.RGBA(0xffffff, 0)
	return core.Gradient{Kind: core.GradientLinear, Angle: 90, Stops: []core.ColorStop{
		{Color: clear, At: core.Pct(0)},
		{Color: core.RGBA(0xffffff, 0.12), At: core.Pct(28)},
		{Color: core.RGBA(0xffffff, 0.28), At: core.Pct(50)},
		{Color: core.RGBA(0xffffff, 0.12), At: core.Pct(72)},
		{Color: clear, At: core.Pct(100)},
	}}
}

// promptSheen slides a compositor-only highlight across the filled share,
// restarting from the fill's start side after a short rest. The motion only
// changes a transform, so it doesn't repaint the window each frame.
func promptSheen(cx *core.Scope, fillWidth *core.Signal[core.Points], rtl bool) core.Node {
	pos := core.NewAnimatedValue(cx, 0)
	sweep := core.Timing(pos, 1, core.TimingConfig{Duration: promptSheenSweep, Easing: core.BezierEasing(core.EaseInOut)})
	cx.StartAnimation(core.Loop(sweep, 0), nil)
	return core.View{
		TestID: "updater.progress.sheen",
		Style: core.Style{
			Position:  core.Absolute,
			Left:      core.Pt(0),
			Top:       core.Pt(0),
			Height:    core.Pct(100),
			Gradients: []core.Gradient{promptSheenGradient()},
		},
		StyleFunc: func() core.Style {
			w := float64(fillWidth.Get())
			band := w * promptSheenShare
			from, to := -band, w
			if rtl {
				// RTL lays the sprite out from the clip's right edge, so
				// mirror the endpoints to keep both ends fully offscreen.
				from, to = band, -w
			}
			return core.Style{
				Width: core.Pt(core.Points(band)),
				Animated: &core.AnimatedStyle{TranslateX: core.Interpolate(pos, core.Interpolation{
					Input:  []float64{0, 1},
					Output: []float64{from, to},
				})},
			}
		},
	}
}

func promptScroll(testID string, children ...core.Node) core.Node {
	return core.Scroll{
		TestID: testID,
		Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), MinWidth: core.Pt(0)},
		Children: []core.Node{
			core.View{Style: core.Style{Padding: core.All(12)}, Children: children},
		},
	}
}

func promptNotesText(markdown string) core.Node {
	return textview.TextView{
		TestID:     "updater.notes.text",
		Markdown:   markdown,
		OpenLinks:  true,
		Selectable: true,
		Styles:     promptMarkdownStyles(),
		LinkHint:   promptLinkHint,
	}
}

func promptLinkHint(h base.LinkHint) core.Node {
	var lines []core.Node
	if h.Title != "" {
		lines = append(lines, core.Text{Content: h.Title, MaxLines: 1, TestID: "link-hint-title",
			Style: promptTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold, MaxWidth: core.Pt(480), Color: core.ColorBackground})})
	}
	if h.Head != "" || h.Rest != "" {
		faded := core.ColorBackground.Faded(0.75)
		ltr := core.Style{WritingDirection: core.WritingLTR}
		lines = append(lines, core.View{TestID: "link-hint-url",
			Style: core.Style{Direction: core.Row, LayoutDirection: core.DirectionLTR, MinWidth: core.Pt(0)},
			Children: []core.Node{
				core.Text{Content: h.Head, MaxLines: 1, Style: promptTypeCaption.Merge(ltr).Merge(core.Style{FlexShrink: core.NoShrink, Color: faded})},
				core.Text{Content: h.Rest, MaxLines: 1, EllipsizeMode: core.EllipsizeMiddle,
					Style: promptTypeCaption.Merge(ltr).Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Color: faded})},
			}})
	}
	return core.View{Style: core.Style{CornerRadius: promptRadiusSmall, Padding: core.Symmetric(4, 8), Gap: 2, Background: core.ColorText},
		Children: lines}
}

// promptMarkdownStyles mirrors ui's TextView typography with the default
// palette roles, so release notes read as app content without linking ui.
func promptMarkdownStyles() textview.Styles {
	semibold := core.Style{FontWeight: core.FontWeightSemibold}
	code := promptTypeCode.Merge(core.Style{Background: core.ColorSurfaceHover, CornerRadius: promptRadiusSmall, Color: core.ColorText})
	alert := func(color core.Color) core.Style {
		return core.Style{BorderColors: core.EdgeColors{Left: color}, Color: core.ColorText}
	}
	size := func(s core.Style, by core.Points) core.Style {
		s.FontSize += by
		s.LineHeight += by + by/3
		return s
	}
	return textview.Styles{
		textview.PartRoot:      promptTypeBody.Merge(core.Style{Color: core.ColorText, Gap: 12, SelectionColor: core.ColorSelection}),
		textview.PartParagraph: {},
		textview.PartHeading:   semibold.Merge(core.Style{Color: core.ColorText, Margin: core.Edges{Top: 8}}),
		textview.PartHeading1:  size(promptTypeHeading, 4),
		textview.PartHeading2:  promptTypeHeading,
		textview.PartHeading3:  promptTypeTitle,
		textview.PartHeading4:  size(promptTypeLabel, 1).Merge(semibold),
		textview.PartHeading5:  promptTypeLabel.Merge(semibold),
		textview.PartHeading6:  promptTypeLabel.Merge(semibold).Merge(core.Style{Color: core.ColorTextMuted}),

		textview.PartBlockquote: {Gap: 8, Padding: core.Edges{Left: 12}, Borders: core.Edges{Left: 3},
			BorderColors: core.EdgeColors{Left: core.ColorBorder}, Color: core.ColorTextMuted},
		textview.PartAlert: {Gap: 4, Padding: core.Symmetric(8, 12), Background: core.ColorSurfaceHover, Borders: core.Edges{Left: 3},
			CornerRadii: core.Corners{TopRight: promptRadiusSmall, BottomRight: promptRadiusSmall}},
		textview.PartAlertNote:      alert(core.ColorAccent),
		textview.PartAlertTip:       alert(core.ColorSuccess),
		textview.PartAlertImportant: alert(core.ColorAccent),
		textview.PartAlertWarning:   alert(core.ColorWarning),
		textview.PartAlertCaution:   alert(core.ColorDanger),
		textview.PartAlertTitle:     promptTypeLabel,
		textview.PartAlertContent:   {Gap: 8},

		textview.PartList:       {Gap: 4},
		textview.PartListItem:   {Direction: core.Row, AlignItems: core.AlignStart, Gap: 8},
		textview.PartListMarker: {Color: core.ColorTextMuted, MinWidth: core.Pt(promptTypeBody.FontSize)},
		textview.PartTaskMarker: semibold.Merge(core.Style{Margin: core.Edges{Top: (promptTypeBody.LineHeight - promptIconSize) / 2},
			FontSize: promptTypeCaption.FontSize, LineHeight: promptTypeCaption.FontSize}),
		textview.PartTaskMarkerChecked: core.Style{Background: core.ColorAccent, Color: core.ColorAccentText},
		textview.PartListItemContent:   {Gap: 4, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		textview.PartTaskDone:          {Color: core.ColorTextMuted, TextDecoration: core.TextDecorationLineThrough},

		textview.PartCodeBlock:       {Background: core.ColorSurfaceHover, CornerRadius: promptRadiusControl, BorderWidth: 1, BorderColor: core.ColorBorder},
		textview.PartCodeBlockHeader: {Direction: core.Row, Gap: 4, Padding: core.All(4), Top: core.Pt(0), Right: core.Pt(0)},
		textview.PartCodeBlockAction: promptTypeCaption.Merge(core.Style{Padding: core.Symmetric(2, 8), CornerRadius: promptRadiusSmall,
			Background: core.ColorBackground, BorderWidth: 1, BorderColor: core.ColorBorder, Color: core.ColorTextMuted,
			Hover: &core.Style{Color: core.ColorText}}),
		textview.PartCodeBlockScroll: {Padding: core.Symmetric(12, 16)},
		textview.PartCodeBlockCode:   promptTypeCode.Merge(core.Style{Color: core.ColorText}),
		textview.PartCode:            code,
		textview.PartKeyboard:        code.Merge(core.Style{Background: core.ColorBackground}),

		textview.PartStrong:        semibold,
		textview.PartEmphasis:      {FontStyle: core.FontStyleItalic},
		textview.PartStrikethrough: {TextDecoration: core.TextDecorationLineThrough},
		textview.PartUnderline:     {TextDecoration: core.TextDecorationUnderline},
		textview.PartMark:          {Background: core.ColorSelection},
		textview.PartSpoiler:       {Background: core.ColorTextMuted, CornerRadius: promptRadiusSmall},
		textview.PartSuperscript:   {FontSize: promptTypeCaption.FontSize, VerticalAlign: core.VerticalAlignSuper},
		textview.PartSubscript:     {FontSize: promptTypeCaption.FontSize, VerticalAlign: core.VerticalAlignSub},
		textview.PartSmall:         {FontSize: promptTypeCaption.FontSize},
		textview.PartLink:          {Color: core.ColorAccent, TextDecoration: core.TextDecorationUnderline, TextDecorationColor: core.ColorAccent.Faded(0.4)},
		textview.PartImage:         {CornerRadius: promptRadiusControl},

		textview.PartTable:           {BorderWidth: 1, BorderColor: core.ColorBorder, CornerRadius: promptRadiusControl, Overflow: core.Hidden},
		textview.PartTableRow:        {Borders: core.Edges{Top: 1}, BorderColors: core.EdgeColors{Top: core.ColorBorder}},
		textview.PartTableHead:       {Background: core.ColorSurfaceHover, Borders: core.Edges{Top: core.Zero}},
		textview.PartTableCell:       {Padding: core.Symmetric(8, 12)},
		textview.PartTableHeaderCell: semibold,
		textview.PartTableActions:    {Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 4},

		textview.PartRule:          {Height: core.Pt(1), Background: core.ColorBorder, Margin: core.Symmetric(8, 0)},
		textview.PartMath:          promptTypeCode,
		textview.PartMathBlock:     promptTypeCode.Merge(core.Style{Padding: core.All(12), Background: core.ColorSurfaceHover, CornerRadius: promptRadiusControl}),
		textview.PartDrawing:       {Background: core.ColorSurfaceHover, CornerRadius: promptRadiusControl},
		textview.PartDrawingScroll: {Padding: core.All(12)},

		textview.PartDetails:       {Gap: 8, Padding: core.Symmetric(8, 12), BorderWidth: 1, BorderColor: core.ColorBorder, CornerRadius: promptRadiusControl},
		textview.PartSummary:       promptTypeLabel.Merge(core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}),
		textview.PartSummaryMarker: {Color: core.ColorTextMuted},

		textview.PartFootnotes: promptTypeCaption.Merge(core.Style{Gap: 4, Padding: core.Edges{Top: 12}, Borders: core.Edges{Top: 1},
			BorderColors: core.EdgeColors{Top: core.ColorBorder}, Color: core.ColorTextMuted}),
		textview.PartFootnote:          {Direction: core.Row, Gap: 8},
		textview.PartFootnoteLabel:     {Color: core.ColorTextMuted},
		textview.PartFootnoteReference: {Color: core.ColorAccent, FontSize: promptTypeCaption.FontSize, VerticalAlign: core.VerticalAlignSuper},
	}
}
