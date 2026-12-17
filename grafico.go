package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders demo scores per crop, deterministic byte-for-byte.
func ChartSVG(s Summary) string {
	colors := map[string]string{"excellent": "#b6f34c", "good": "#4ade80", "possible": "#facc15", "hard": "#f87171"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 620" role="img" aria-label="Crop scores for the demo balcony profile">` + "\n")
	b.WriteString(`<rect width="880" height="620" fill="#0a1408"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#f2ffe0">ARA 1096 — Crop score for the demo balcony (0–100)</text>` + "\n")
	b.WriteString(`<text x="40" y="72" font-family="monospace" font-size="14" fill="#a8c98a">6 h sun · 2.4 m² pots · 6 L/day · beginner · 2026-12-17</text>` + "\n")
	for _, th := range []struct {
		v int
		l string
	}{{40, "possible 40"}, {60, "good 60"}, {80, "excellent 80"}} {
		x := 250 + float64(th.v)/100*520
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="92" x2="%.1f" y2="560" stroke="#b6f34c" stroke-dasharray="5 5" opacity="0.45"/><text x="%.1f" y="584" font-family="monospace" font-size="12" fill="#cdeeb0">%s</text>`+"\n", x, x, x-34, th.l))
	}
	for i, r := range s.Recommendations {
		y := 96 + i*38
		w := float64(r.Score) / 100 * 520
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#e6f5d2">%s</text>`, y+19, r.Crop.NameEN))
		b.WriteString(fmt.Sprintf(`<rect x="250" y="%d" width="520" height="24" rx="8" fill="#ffffff" opacity="0.07"/>`, y))
		b.WriteString(fmt.Sprintf(`<rect x="250" y="%d" width="%.1f" height="24" rx="8" fill="%s"/>`, y, w, colors[r.Verdict]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%d</text>`+"\n", 262+w, y+18, r.Score))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
