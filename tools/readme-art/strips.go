package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// strip is a thin transparent divider above one README section. Its motif
// hints at the section, and it is decorative, so its alt text is empty.
type strip struct {
	name, heading string
	draw          func(palette) string
}

const stripH = 26

// scatter returns a generator fixed per motif, so output never changes.
func scatter(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 7)) }

var strips = []strip{
	{"glance", "## At a glance", func(p palette) string { // A scope trace.
		return fmt.Sprintf(`<path d="M0 13H250l8-5l8 5h10l7 9l12-20l10 16l5-5H600" fill="none" stroke="%s" stroke-width="2" stroke-linejoin="round"/>`, p.accent)
	}},
	{"upstream", "## Upstream", func(p palette) string { // Branches rejoining a trunk.
		var b strings.Builder
		fmt.Fprintf(&b, `<path d="M0 20H600" stroke="%s" stroke-width="2"/>`, p.line)
		for x := 60; x < 560; x += 130 {
			fmt.Fprintf(&b, `<path d="M%d 20C%d 20 %d 6 %d 6H%dC%d 6 %d 20 %d 20" fill="none" stroke="%s" stroke-width="2"/><circle cx="%d" cy="6" r="4" fill="%s"/>`,
				x, x+14, x+10, x+24, x+50, x+64, x+60, x+74, p.accent, x+37, p.accent)
		}
		return b.String()
	}},
	{"measured", "## Measured", func(p palette) string { // A ruler.
		var b strings.Builder
		for i := range 61 {
			h, c := 8, p.line
			if i%10 == 0 {
				h, c = 22, p.accent
			} else if i%5 == 0 {
				h = 14
			}
			fmt.Fprintf(&b, `<path d="M%d 24v-%d" stroke="%s" stroke-width="2"/>`, min(599, max(1, i*10)), h, c)
		}
		return b.String()
	}},
	{"stack", "## The stack", func(p palette) string { // Linked modules.
		var b strings.Builder
		fmt.Fprintf(&b, `<path d="M0 13H600" stroke="%s" stroke-width="2"/>`, p.line)
		for i := range 7 {
			fill := p.node
			if i%3 == 0 {
				fill = p.core
			}
			fmt.Fprintf(&b, `<rect x="%d" y="4" width="44" height="18" rx="4" fill="%s" stroke="%s" stroke-width="1.5"/>`, 20+i*86, fill, p.accent)
		}
		return b.String()
	}},
	{"projects", "## Core projects", func(p palette) string { // Matrix tiles, as in the hero.
		return tileRow(p, 2)
	}},
	{"next", "## Where the stack goes next", func(p palette) string { // Chevrons gaining strength.
		var b strings.Builder
		for i := range 24 {
			fmt.Fprintf(&b, `<path d="M%d 4l9 9l-9 9" fill="none" stroke="%s" stroke-width="3" stroke-opacity="%.2f"/>`, 6+i*25, p.accent, 0.12+float64(i)*0.038)
		}
		return b.String()
	}},
	{"research", "## Research & publications", func(p palette) string { // A spike raster.
		var b strings.Builder
		r := scatter(3)
		for row := range 3 {
			for x := 2 + r.IntN(8); x < 600; x += 5 + r.IntN(16) {
				c := p.line
				if r.IntN(4) == 0 {
					c = p.accent
				}
				fmt.Fprintf(&b, `<path d="M%d %dv6" stroke="%s" stroke-width="2"/>`, x, 2+row*8, c)
			}
		}
		return b.String()
	}},
	{"also", "## Also built", func(p palette) string { // Loose modules.
		var b strings.Builder
		r := scatter(5)
		for i := range 20 {
			paint := fmt.Sprintf(`fill="none" stroke="%s" stroke-width="1.5" stroke-dasharray="3 3"`, p.line)
			if i%4 == 1 {
				paint = fmt.Sprintf(`fill="%s"`, p.accent)
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="14" height="14" rx="3" %s/>`, 8+i*30, 2+r.IntN(9), paint)
		}
		return b.String()
	}},
	{"tech", "### Stack", func(p palette) string { // A bus of bits.
		var b strings.Builder
		r := scatter(11)
		for i := range 50 {
			if r.IntN(2) == 0 {
				fmt.Fprintf(&b, `<rect x="%d" y="5" width="4" height="16" fill="%s"/>`, 4+i*12, p.accent)
			} else {
				fmt.Fprintf(&b, `<rect x="%d" y="5.75" width="6.5" height="14.5" rx="3" fill="none" stroke="%s" stroke-width="1.5"/>`, 3+i*12, p.line)
			}
		}
		return b.String()
	}},
	{"activity", "### GitHub activity", func(p palette) string { // The snake on its grid.
		var b strings.Builder
		for i := range 40 {
			paint := fmt.Sprintf(`fill="none" stroke="%s" stroke-opacity="0.6"`, p.line)
			if i >= 17 && i < 23 {
				paint = fmt.Sprintf(`fill="%s"`, p.accent)
			}
			fmt.Fprintf(&b, `<rect x="%.1f" y="7.5" width="11" height="11" rx="2" %s/>`, 2.5+float64(i)*15, paint)
		}
		return b.String()
	}},
}

func tileRow(p palette, rows int) string {
	var b strings.Builder
	r := scatter(17)
	for row := range rows {
		for c := range 46 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="10" height="10" rx="2" fill="%s"/>`, 2+c*13, 1+row*13, p.tiles[[]int{0, 0, 1, 0, 2, 1}[r.IntN(6)]])
		}
	}
	return b.String()
}

func (s strip) render(p palette) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 600 %d">%s</svg>`+"\n", stripH, s.draw(p))
}

// footer echoes the hero: the same tiles, thinning out down the page, and slower.
func footer(p palette) string {
	css := fmt.Sprintf(`@keyframes wave{0%%,60%%,100%%{fill:%s}20%%{fill:%s}38%%{fill:%s}}
.c{animation:wave 9s linear infinite}
@media (prefers-reduced-motion:reduce){.c{animation:none}}
`, p.tiles[0], p.tiles[2], p.tiles[1])
	var b strings.Builder
	r := scatter(19)
	for row := range 4 {
		for c := range 22 {
			if r.IntN(4) < row { // Later rows lose more tiles.
				continue
			}
			fmt.Fprintf(&b, `<rect class="c" x="%d" y="%d" width="21" height="21" rx="3" fill="%s" style="animation-delay:%.2fs"/>`+"\n",
				27+c*25, 14+row*25, p.tiles[(c+row)%3], float64(c+row)*0.2-12)
		}
	}
	return svg(p, 600, 124, "Footer", css, b.String())
}
