package main

import (
	"fmt"
	"strings"
)

// card is one core project with a single headline. proof is README text in
// section that backs it; a headline with digits must appear in its proof.
type card struct {
	id, name, layer string
	headline        string
	lines           [2]string
	inProgress      bool
	section, proof  string
}

var cards = []card{
	{"tessl", "tessl", "Kernels", "3.06–4.37×", [2]string{"faster EmbedGemma 2 inference", "than PyTorch MPS"}, false, "Measured", "3.06–4.37× faster bf16 inference** than PyTorch MPS"},
	{"sparsl", "sparsl", "Kernels", "Bit for bit", [2]string{"reproducible kernels for", "spiking-network simulation"}, false, "Core projects", "results reproduce bit for bit"},
	{"ojas", "ojas", "Engines", "−78%", [2]string{"peak training memory with", "activation checkpointing"}, false, "Measured", "Activation checkpointing cuts peak **18.08 → 3.96 GB (−78%)"},
	{"gusset", "Gusset", "Engines", "8.5×", [2]string{"cheaper calls from a Go", "service into Rust"}, false, "Measured", "Go→Rust serial call **90.3 → 10.6 µs (8.5×)"},
	{"devmap", "DevCouncil · DevMap", "Agent tools", "1.6–21×", [2]string{"faster cold indexing than", "four rival code-graph tools"}, false, "Measured", "1.6–21× faster cold index** and **2.2–107× faster unchanged-tree refresh** than four rival code-graph tools"},
	{"manvi", "MANVI", "Agent tools", "−54%", [2]string{"coding-agent input tokens", "across 600 runs"}, false, "Measured", "**245,117 → 110,621 (−54%)** and steps **9.63 → 4.69** across **600 pre-registered runs**"},
	{"jarvis", "Jarvis", "Agent tools", "No model", [2]string{"decisions when replaying", "learned desktop tasks"}, false, "Core projects", "with no model decisions"},
	{"waylode", "Waylode", "Products", "1.11 ms", [2]string{"to refresh 30k commits,", "down from 25.19 ms"}, false, "Measured", "30k-commit refresh 25.19 → 1.11 ms"},
	{"scholarlm", "ScholarLM", "Products", "97.7%", [2]string{"precision on the LitQA2", "questions it answered"}, false, "Measured", "97.7% (`85/87`) precision on public LitQA2"},
	{"devtype", "DevType", "Products", "Offline", [2]string{"proofread, rewrite and", "translate, all on your Mac"}, false, "Core projects", "run on Apple Foundation Models offline"},
	{"vani", "Vani", "Products", "0.17 s", [2]string{"best time for a 500-posting", "update, down from 2.92 s"}, false, "Core projects", "500-posting update 2.92 → 0.17 s min"},
	{"binn", "BINN", "Research", "0.8320", [2]string{"on Spiking Heidelberg Digits,", "12 of 12 seeds at 0.80 or more"}, false, "Core projects", "Spiking Heidelberg Digits (0.8320, 12/12 seeds ≥ 0.80)"},
	{"spiketrack", "SpikeTrack", "Research", "0.5695", [2]string{"held-out HOTA, against", "0.5700 at full precision"}, true, "Core projects", "0.5695 held-out HOTA vs 0.5700 fp32"},
	{"lappi", "Lappi", "Research", "0.857", [2]string{"top-1 on typed choices", "in the v0.1 preview"}, true, "Core projects", "v0.1 preview 0.857 choice top-1"},
	{"nanolab", "nanolab", "Research", "378/378", [2]string{"checks passing in a small", "language-model training lab"}, false, "Core projects", "Instrumented small-LM training lab (378/378 checks passing)"},
	{"gemma", "gemma-metal", "Research", "Split KV", [2]string{"ring caches for sliding", "and global attention"}, true, "Core projects", "split sliding/global KV ring caches"},
}

func (c card) alt() string {
	return c.name + ": " + c.headline + " " + c.lines[0] + " " + c.lines[1]
}

// glyph draws the layer's symbol in a 48 by 36 box.
func glyph(p palette, layer string) string {
	var b strings.Builder
	switch layer {
	case "Kernels": // Matrix tiles.
		for i := range 12 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="10" height="10" rx="2" fill="%s"/>`, i%4*13, i/4*13, p.tiles[(i%4+i/4)%3])
		}
	case "Engines": // Two halves joined at a boundary.
		fmt.Fprintf(&b, `<rect y="6" width="18" height="24" rx="4" fill="%s"/><rect x="30" y="6" width="18" height="24" rx="4" fill="none" stroke="%s" stroke-width="2"/><path d="M18 13h12M18 23h12" stroke="%s" stroke-width="2"/>`, p.accent, p.accent, p.line)
	case "Agent tools": // A small code graph.
		fmt.Fprintf(&b, `<path d="M7 18L26 6L42 17L26 30ZL42 17" fill="none" stroke="%s" stroke-width="2"/>`, p.line)
		for _, c := range [][2]int{{7, 18}, {26, 6}, {42, 17}, {26, 30}} {
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="5" fill="%s"/>`, c[0], c[1], p.accent)
		}
	case "Products": // A window.
		fmt.Fprintf(&b, `<rect x="2" y="3" width="44" height="30" rx="4" fill="none" stroke="%s" stroke-width="2"/><path d="M2 12H46" stroke="%s" stroke-width="2"/><path d="M9 20H32M9 26H24" stroke="%s" stroke-width="3" stroke-linecap="round"/>`, p.accent, p.accent, p.line)
	case "Research": // Spikes.
		for i, h := range []int{12, 26, 8, 34, 16, 22, 10} {
			c := p.line
			if h > 20 {
				c = p.accent
			}
			fmt.Fprintf(&b, `<path d="M%d 35v-%d" stroke="%s" stroke-width="3" stroke-linecap="round"/>`, 3+i*7, h, c)
		}
	}
	return b.String()
}

func (c card) render(p palette) string {
	tag := c.layer
	if c.inProgress {
		tag = "In progress"
	}
	body := fmt.Sprintf(`<text x="16" y="32" font-size="17" font-weight="600">%s</text><text x="284" y="32" font-size="14" text-anchor="end" class="m">%s</text>
<text x="16" y="82" font-size="32" font-weight="700" style="fill:%s">%s</text>
<g transform="translate(236 50)">%s</g>
<text x="16" y="110" font-size="16" class="m">%s</text><text x="16" y="131" font-size="16" class="m">%s</text>
`, escape(c.name), tag, p.accent, escape(c.headline), glyph(p, c.layer), escape(c.lines[0]), escape(c.lines[1]))
	return svg(p, 300, 148, c.alt(), "", body)
}
