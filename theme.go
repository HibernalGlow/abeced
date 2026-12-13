package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Swiss Modernism × Editorial × subtle Industrial visual tokens (Draft).
// Normative source of truth: repository root `.design` (schema: design.v1, status: bootstrap).
// Every color token uses style.LightDark so the launcher follows macOS / OS
// appearance with independently tuned light and dark palettes (never naive inversion).
var (
	// tokens.color.surface.*
	swCanvas         = s.LightDark(s.Hex("#F7F6F2"), s.Hex("#111110"))
	swPanel          = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#181816"))
	swSubtle         = s.LightDark(s.Hex("#EEEDE8"), s.Hex("#222220"))
	swHairline       = s.LightDark(s.Hex("#D9D7D0"), s.Hex("#2C2C29"))
	swHairlineStrong = s.LightDark(s.Hex("#141413"), s.Hex("#F2F0EA"))

	// tokens.color.ink.*
	swInkPrimary   = s.LightDark(s.Hex("#141413"), s.Hex("#F2F0EA"))
	swInkSecondary = s.LightDark(s.Hex("#575652"), s.Hex("#A6A49C"))
	swInkMuted     = s.LightDark(s.Hex("#8C8A83"), s.Hex("#6B6963"))
	swInkInverse   = s.LightDark(s.Hex("#F7F6F2"), s.Hex("#111110"))

	// tokens.color.accent.* — reserved strictly for active focus/selection/scrubbing.
	swSignal     = s.LightDark(s.Hex("#E03A24"), s.Hex("#FF5238"))
	swSignalSoft = s.LightDark(s.Hex("#FCEAE7"), s.Hex("#2D1815"))

	// Crisp utilitarian state layers.
	swRowHover    = swInkPrimary.Alpha(0.05).Over(swCanvas)
	swRowPressed  = swInkPrimary.Alpha(0.09).Over(swCanvas)
	swRailHover   = swInkPrimary.Alpha(0.07).Over(swCanvas)
	swSignalHover = swInkInverse.Alpha(0.10).Over(swSignal)

	// tokens.radius.* (sharp / micro-radius <= 4px).
	swRadiusNone  = float32(0)
	swRadiusMicro = float32(2)
	swRadiusSm    = float32(4)

	// tokens.motion.* — crisp, mechanical, zero-bounce transitions.
	swFastAnim = ui.Animation{
		Duration: 90 * time.Millisecond,
		Ease:     ui.EaseOut,
		Oklab:    true,
	}
	swFastTransition = &ui.Transition{
		Animation: swFastAnim,
		Colors:    true,
	}
)

// surfaceHex matches the native window canvas before its first rendered frame.
func surfaceHex(dark bool) string {
	if dark {
		return "#111110"
	}
	return "#F7F6F2"
}
