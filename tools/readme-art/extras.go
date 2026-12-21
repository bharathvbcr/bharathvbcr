package main

import (
	"fmt"
	"strconv"
	"strings"
)

// peak is one memory comparison. Values keep the README's own units; bars
// convert them to GB so all three share a scale.
type peak struct {
	project, what         string
	before, after         string
	beforeUnit, afterUnit string
	outOfMemory           bool // before is where the baseline ran out, not a finished run
	proof                 string
}

var peaks = []peak{
	{"ojas", "Activation checkpointing, 0.8B model", "18.08", "3.96", "GB", "GB", false, "Activation checkpointing cuts peak **18.08 → 3.96 GB"},
	{"ojas", "LoRA gradient skipping, 2B model", "11.81", "6.63", "GB", "GB", false, "LoRA `dW`-skip cuts peak **11.81 → 6.63 GB"},
	{"tessl", "Long mixed-length inputs, against PyTorch", "33.6", "1,911", "GiB", "MiB", true, "fits 4K–6K ragged workloads in **≤1,911 MiB** where PyTorch OOMs at 33.6 GiB"},
}

var bytesPer = map[string]float64{"GB": 1e9, "GiB": 1 << 30, "MiB": 1 << 20}

// gigabytes converts a README figure to GB.
func gigabytes(value, unit string) (float64, error) {
	n, err := strconv.ParseFloat(strings.ReplaceAll(value, ",", ""), 64)
	if err != nil {
		return 0, err
	}
	size, ok := bytesPer[unit]
	if !ok || !(n > 0) {
		return 0, fmt.Errorf("bad memory figure %q %q", value, unit)
	}
	return n * size / 1e9, nil
}

func (k peak) figure() string {
	if k.outOfMemory {
		return fmt.Sprintf("≤%s %s vs %s %s", k.after, k.afterUnit, k.before, k.beforeUnit)
	}
	return fmt.Sprintf("%s → %s %s", k.before, k.after, k.afterUnit)
}

func memory(p palette) (string, error) {
	const rowH, maxGB = 92, 36.5
	var b strings.Builder
	for i, k := range peaks {
		before, err := gigabytes(k.before, k.beforeUnit)
		if err != nil {
			return "", err
		}
		after, err := gigabytes(k.after, k.afterUnit)
		if err != nil {
			return "", err
		}
		if after >= before || before > maxGB {
			return "", fmt.Errorf("%s: %s does not fit the chart", k.project, k.figure())
		}
		y, scale := 24+i*rowH, 544/maxGB
		paint := fmt.Sprintf(`fill="%s" stroke="%s"`, p.track, p.line)
		if k.outOfMemory {
			paint = fmt.Sprintf(`fill="%s" stroke="%s" stroke-width="1.5" stroke-dasharray="5 4"`, p.track, p.accent)
		}
		fmt.Fprintf(&b, `<text x="28" y="%d" font-size="19" font-weight="700">%s</text><text x="572" y="%d" font-size="17" text-anchor="end" style="font-family:%s">%s</text>
<text x="28" y="%d" font-size="16" class="m">%s</text>
<rect x="28" y="%d" width="%.1f" height="11" rx="3" %s/><rect x="28" y="%d" width="%.1f" height="11" rx="3" fill="%s"/>
`, y+16, k.project, y+16, mono, escape(k.figure()), y+38, escape(k.what), y+48, before*scale, paint, y+62, after*scale, p.accent)
	}
	y := 24 + len(peaks)*rowH + 12
	fmt.Fprintf(&b, `<rect x="28" y="%d" width="14" height="14" rx="3" fill="%s" stroke="%s"/><text x="50" y="%d" font-size="16" class="m">Before</text>
<rect x="122" y="%d" width="14" height="14" rx="3" fill="%s"/><text x="144" y="%d" font-size="16" class="m">Now</text>
<rect x="204" y="%d" width="14" height="14" rx="3" fill="%s" stroke="%s" stroke-width="1.5" stroke-dasharray="4 3"/><text x="226" y="%d" font-size="16" class="m">PyTorch, out of memory</text>
<text x="572" y="%d" font-size="16" text-anchor="end" class="m">Same scale</text>
`, y-12, p.track, p.line, y, y-12, p.accent, y, y-12, p.track, p.accent, y, y)
	return svg(p, 600, y+24, "Peak memory, before and after, for ojas and tessl", "", b.String()), nil
}

// techLayers runs from what users touch down to the hardware.
var techLayers = []struct {
	name  string
	tools []string
}{
	{"Product", []string{"TypeScript", "React", "Svelte 5", "Tauri 2", "MCP"}},
	{"ML", []string{"PyTorch", "MLX", "Vertex AI"}},
	{"Systems", []string{"Rust", "Go", "Swift", "Metal 4", "CUDA"}},
}

func techAlt() string {
	parts := make([]string, len(techLayers))
	for i, l := range techLayers {
		parts[i] = l.name + ": " + strings.Join(l.tools, ", ")
	}
	return "Tech stack. " + strings.Join(parts, ". ") + "."
}

// tech draws the layers resting on each other, darkest at the base.
func tech(p palette) string {
	const gap, pitch = 10, 104
	var b strings.Builder
	for i, l := range techLayers {
		y := 16 + i*pitch
		fill, text := p.node, p.text
		if i == len(techLayers)-1 {
			fill, text = p.core, p.coreText
		}
		if i > 0 { // Pins joining this layer to the one above.
			for x := 58; x < 560; x += 44 {
				fmt.Fprintf(&b, `<path d="M%d %dv12" stroke="%s" stroke-width="3"/>`, x, y-12, p.line)
			}
		}
		fmt.Fprintf(&b, `<rect x="16" y="%d" width="568" height="92" rx="10" fill="%s"/><text x="28" y="%d" font-size="16" class="m">%s</text>`+"\n", y, p.band, y+24, l.name)
		w := (544 - gap*(len(l.tools)-1)) / len(l.tools)
		for j, t := range l.tools {
			x := 28 + j*(w+gap)
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="42" rx="6" fill="%s" stroke="%s"/><text x="%d" y="%d" font-size="16" font-weight="600" text-anchor="middle" style="fill:%s">%s</text>`+"\n",
				x, y+37, w, fill, p.line, x+w/2, y+64, text, escape(t))
		}
	}
	return svg(p, 600, 16+len(techLayers)*pitch+4, techAlt(), "", b.String())
}
