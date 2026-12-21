// Command readme-art renders the profile README's graphics as self-contained
// SVGs, one file per GitHub theme.
//
// GitHub serves README SVGs as images, so nothing here may rely on scripts,
// external fonts or links. Motion is CSS only, so prefers-reduced-motion can
// switch it off.
//
// Usage, from this directory:
//
//	go run . -out ../../assets
package main

import (
	_ "embed"
	"encoding/json/v2"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

//go:embed results.json
var resultsJSON []byte

const (
	sans = `-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif`
	mono = `ui-monospace,SFMono-Regular,Menlo,Consolas,monospace`
)

// palette holds one theme's colors. The dark values match the stat cards in
// scripts/gen_stats_cards.py.
type palette struct {
	name, bg, band, node, core, line, track, accent, text, muted, coreText string
	tiles                                                                  [3]string
}

var themes = []palette{
	{
		name: "dark", bg: "#1a0000", band: "#2a0000", node: "#4a0000", core: "#8B0000",
		line: "#b34747", track: "#4a0000", accent: "#ff6b6b", text: "#ffffff", muted: "#d9b3b3",
		coreText: "#ffffff", tiles: [3]string{"#3a0000", "#8B0000", "#ff6b6b"},
	},
	{
		name: "light", bg: "#fff5f5", band: "#ffe8e8", node: "#ffffff", core: "#8B0000",
		line: "#b34747", track: "#f0c4c4", accent: "#8B0000", text: "#2a0000", muted: "#6b3333",
		coreText: "#ffffff", tiles: [3]string{"#f7d4d4", "#d97a7a", "#8B0000"},
	},
}

type result struct {
	Project string `json:"project"`
	Metric  string `json:"metric"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Unit    string `json:"unit"`
}

// figure is the exact text shown in the panel and required in the README table.
func (r result) figure() string {
	return strings.TrimSpace(r.Before + " → " + r.After + " " + r.Unit)
}

// remaining is after/before, the filled share of the bar.
func (r result) remaining() (float64, error) {
	parse := func(s string) (float64, error) {
		return strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
	}
	before, err := parse(r.Before)
	if err != nil {
		return 0, fmt.Errorf("%s before: %w", r.Project, err)
	}
	after, err := parse(r.After)
	if err != nil {
		return 0, fmt.Errorf("%s after: %w", r.Project, err)
	}
	if !(after > 0 && after < before) {
		return 0, fmt.Errorf("%s: want 0 < after < before, got %q", r.Project, r.figure())
	}
	return after / before, nil
}

func loadResults() ([]result, error) {
	var rs []result
	if err := json.Unmarshal(resultsJSON, &rs, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("results.json: %w", err)
	}
	if len(rs) == 0 {
		return nil, fmt.Errorf("results.json: no results")
	}
	return rs, nil
}

var escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace

// svg wraps body in a rounded card with an accessible title.
func svg(p palette, w, h int, title, css, body string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-labelledby="t">
<title id="t">%s</title>
<style>
text{font-family:%s;fill:%s}
.m{fill:%s}
%s</style>
<rect width="%d" height="%d" rx="15" fill="%s"/>
%s</svg>
`, w, h, escape(title), sans, p.text, p.muted, css, w, h, p.bg, body)
}

// hero draws the name beside a tile grid crossed by a diagonal wavefront, the
// order in which a blocked matrix multiply can fill its output.
func hero(p palette) string {
	const rows, cols, pitch = 6, 7, 25
	css := fmt.Sprintf(`@keyframes wave{0%%,55%%,100%%{fill:%s}18%%{fill:%s}34%%{fill:%s}}
.c{animation:wave 4s linear infinite}
@media (prefers-reduced-motion:reduce){.c{animation:none}}
`, p.tiles[0], p.tiles[2], p.tiles[1])
	var b strings.Builder
	fmt.Fprintf(&b, `<text x="28" y="80" font-size="36" font-weight="700">Bharath Chandra</text>
<text x="28" y="116" font-size="18" style="fill:%s">Performance-first systems</text>
<text x="28" y="142" font-size="18" class="m">GPU runtimes · Research</text>
`, p.accent)
	for r := range rows {
		for c := range cols {
			d := r + c
			// Resting colors, seen when motion is off: one band of the wave.
			rest := p.tiles[0]
			switch d {
			case 5:
				rest = p.tiles[2]
			case 3, 4:
				rest = p.tiles[1]
			}
			fmt.Fprintf(&b, `<rect class="c" x="%d" y="%d" width="21" height="21" rx="3" fill="%s" style="animation-delay:%.2fs"/>`+"\n",
				402+c*pitch, 22+r*pitch, rest, float64(d)*0.14-5.5)
		}
	}
	return svg(p, 600, 190, "Bharath Chandra: performance-first systems, GPU runtimes, research", css, b.String())
}

// panel draws one before/after bar per result, each scaled to its own baseline.
// The bars do not animate: a partly grown bar would show a wrong ratio.
func panel(p palette, rs []result) (string, error) {
	const width, rowH = 544, 88
	var b strings.Builder
	titles := make([]string, 0, len(rs))
	for i, r := range rs {
		share, err := r.remaining()
		if err != nil {
			return "", err
		}
		y := 24 + i*rowH
		titles = append(titles, r.Project+" "+r.figure())
		fmt.Fprintf(&b, `<text x="28" y="%d" font-size="20" font-weight="700">%s</text>
<text x="572" y="%d" font-size="19" text-anchor="end" style="font-family:%s">%s</text>
<text x="28" y="%d" font-size="16" class="m">%s</text>
<rect x="28" y="%d" width="%d" height="14" rx="3" fill="%s"/>
<rect x="28" y="%d" width="%.1f" height="14" rx="3" fill="%s"/>
`, y+18, escape(r.Project), y+18, mono, escape(r.figure()), y+42, escape(r.Metric),
			y+54, width, p.track, y+54, share*width, p.accent)
	}
	y := 24 + len(rs)*rowH + 14
	fmt.Fprintf(&b, `<rect x="28" y="%d" width="14" height="14" rx="3" fill="%s"/><text x="50" y="%d" font-size="16" class="m">Before</text>
<rect x="122" y="%d" width="14" height="14" rx="3" fill="%s"/><text x="144" y="%d" font-size="16" class="m">After (shorter is better)</text>
`, y-12, p.track, y, y-12, p.accent, y)
	return svg(p, 600, y+24, "Before and after: "+strings.Join(titles, "; "), "", b.String()), nil
}

type node struct {
	id, label  string
	x, w, band int
}

type edge struct {
	from, to string
	optional bool // dotted in the README's Mermaid source
	path     string
}

const (
	bandPitch  = 138
	nodeOffset = 34
	nodeH      = 44
)

var bands = []string{"Products", "Agent tools", "Engines", "Kernels", "Research"}

var nodes = []node{
	{"devtype", "DevType", 28, 104, 0},
	{"waylode", "Waylode", 164, 104, 0},
	{"scholarlm", "ScholarLM", 300, 104, 0},
	{"vani", "Vani", 436, 104, 0},
	{"devmap", "DevCouncil · DevMap", 28, 200, 1},
	{"manvi", "MANVI", 284, 104, 1},
	{"jarvis", "Jarvis", 436, 104, 1},
	{"gusset", "Gusset", 100, 140, 2},
	{"ojas", "ojas", 300, 200, 2},
	{"sparsl", "sparsl", 28, 112, 3},
	{"tessl", "tessl", 230, 180, 3},
	{"binn", "BINN", 28, 116, 4},
	{"gemma", "gemma-metal", 156, 124, 4},
	{"spiketrack", "SpikeTrack", 292, 116, 4},
	{"lappi", "Lappi", 424, 116, 4},
}

// Node rows span y 50-94, 188-232, 326-370, 464-508 and 602-646. Kernels sit
// between the engines above and the research below, so most edges cross one gap.
var edges = []edge{
	{"ojas", "tessl", false, "M330 370C330 415 320 420 320 464"},
	{"ojas", "gusset", false, "M300 348H240"},
	{"lappi", "tessl", false, "M448 602C448 555 385 555 385 508"},
	{"lappi", "ojas", false, "M476 602V370"},
	{"binn", "sparsl", false, "M108 602C108 555 96 555 96 508"},
	{"binn", "tessl", true, "M130 602C130 555 254 555 254 508"},
	{"gemma", "tessl", false, "M224 602C224 555 296 555 296 508"},
	{"spiketrack", "tessl", false, "M336 602V508"},
	{"spiketrack", "ojas", false, "M376 602C376 555 438 555 438 508V370"},
	{"devmap", "gusset", false, "M128 232C128 280 140 280 140 326"},
	{"manvi", "devmap", false, "M284 210H228"},
	{"manvi", "gusset", false, "M320 232C320 280 222 280 222 326"},
	{"jarvis", "manvi", false, "M436 210H388"},
	{"waylode", "devmap", false, "M188 94C188 141 150 141 150 188"},
	{"waylode", "manvi", false, "M246 94C246 141 312 141 312 188"},
	{"waylode", "gusset", false, "M216 94C216 141 256 141 256 188V232C256 280 186 280 186 326"},
	{"scholarlm", "devmap", true, "M330 94C330 141 180 141 180 188"},
	{"scholarlm", "waylode", true, "M300 72H268"},
	{"devtype", "devmap", true, "M80 94C80 141 118 141 118 188"},
	{"devtype", "waylode", true, "M132 72H164"},
	{"vani", "manvi", false, "M478 94C478 141 360 141 360 188"},
	{"vani", "tessl", true, "M540 82H546Q554 82 554 90V478Q554 486 546 486H410"},
	{"vani", "lappi", true, "M540 62H560Q568 62 568 70V616Q568 624 560 624H540"},
	{"vani", "devmap", true, "M456 94C456 141 210 141 210 188"},
}

// stack draws the dependency map. Pulses run from a project to what it builds on.
func stack(p palette) string {
	css := fmt.Sprintf(`.e{fill:none;stroke:%s;stroke-width:1.6}
.o{stroke-dasharray:5 5}
.p{fill:none;stroke:%s;stroke-width:3.5;stroke-linecap:round;stroke-dasharray:5 115;stroke-dashoffset:5;animation:run 3.6s linear infinite}
@keyframes run{from{stroke-dashoffset:5}to{stroke-dashoffset:-115}}
@media (prefers-reduced-motion:reduce){.p{animation:none;display:none}}
`, p.line, p.accent)
	var b strings.Builder
	fmt.Fprintf(&b, `<defs><marker id="a" viewBox="0 0 8 8" refX="7.5" refY="4" markerWidth="8" markerHeight="8" markerUnits="userSpaceOnUse" orient="auto"><path d="M0 0L8 4L0 8Z" fill="%s"/></marker></defs>
`, p.line)
	for i, label := range bands {
		y := 16 + i*bandPitch
		fmt.Fprintf(&b, `<rect x="16" y="%d" width="568" height="92" rx="10" fill="%s"/><text x="28" y="%d" font-size="16" class="m">%s</text>
`, y, p.band, y+23, label)
	}
	for _, e := range edges {
		class := "e"
		if e.optional {
			class = "e o"
		}
		fmt.Fprintf(&b, `<path class="%s" d="%s" marker-end="url(#a)"/>`+"\n", class, e.path)
	}
	for i, e := range edges {
		if !e.optional {
			fmt.Fprintf(&b, `<path class="p" pathLength="100" d="%s" style="animation-delay:-%.1fs"/>`+"\n", e.path, float64(i*7%36)/10)
		}
	}
	for _, n := range nodes {
		fill, text := p.node, p.text
		if n.band == 3 {
			fill, text = p.core, p.coreText
		}
		y := 16 + n.band*bandPitch + nodeOffset
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="6" fill="%s" stroke="%s"/><text x="%d" y="%d" font-size="16" font-weight="600" text-anchor="middle" style="fill:%s">%s</text>
`, n.x, y, n.w, nodeH, fill, p.line, n.x+n.w/2, y+28, text, escape(n.label))
	}
	fmt.Fprintf(&b, `<path class="e" d="M28 686H64" marker-end="url(#a)"/><text x="74" y="691" font-size="16" class="m">Builds on</text>
<path class="e o" d="M176 686H212" marker-end="url(#a)"/><text x="222" y="691" font-size="16" class="m">Optional, model or tooling link</text>
`)
	return svg(p, 600, 710, "Dependency map of the stack, grouped into products, agent tools, engines, kernels and research", css, b.String())
}

// render returns every asset by file name.
func render() (map[string]string, error) {
	rs, err := loadResults()
	if err != nil {
		return nil, err
	}
	files := make(map[string]string)
	for _, p := range themes {
		results, err := panel(p, rs)
		if err != nil {
			return nil, err
		}
		mem, err := memory(p)
		if err != nil {
			return nil, err
		}
		files["memory-"+p.name+".svg"] = mem
		files["tech-"+p.name+".svg"] = tech(p)
		files["hero-"+p.name+".svg"] = hero(p)
		files["results-"+p.name+".svg"] = results
		files["stack-"+p.name+".svg"] = stack(p)
		files["upstream-"+p.name+".svg"] = upstream(p)
		files["speedups-"+p.name+".svg"] = speedupChart(p)
		files["tokens-"+p.name+".svg"] = waterfall(p)
		files["litqa2-"+p.name+".svg"] = answers(p)
		files["timeline-"+p.name+".svg"] = timeline(p)
		files["roadmap-"+p.name+".svg"] = roadmapChart(p)
		files["footer-"+p.name+".svg"] = footer(p)
		for _, c := range cards {
			files["card-"+c.id+"-"+p.name+".svg"] = c.render(p)
		}
		for _, s := range strips {
			files["strip-"+s.name+"-"+p.name+".svg"] = s.render(p)
		}
	}
	return files, nil
}

func main() {
	out := flag.String("out", "../../assets", "directory to write the SVGs to")
	flag.Parse()
	files, err := render()
	if err != nil {
		log.Fatal(err)
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(*out, name), []byte(body), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
