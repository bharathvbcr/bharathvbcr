package main

import (
	"fmt"
	"math"
	"strings"
)

// claim ties something a graphic states to README text that must back it.
// Tests fail if the text is no longer in that section.
type claim struct{ section, text string }

type contribution struct {
	repo, ref, detail string
	merged            bool
	proof             string
}

// contributions are in merge order; the open one comes last.
var contributions = []contribution{
	{"rust-lang/libc", "#5609", "Apple SIGPIPE fcntl commands", true, "[#5609](https://github.com/rust-lang/libc/pull/5609)), shipped in"},
	{"madsmtm/objc2", "#870", "Metal tensor calls marked unsafe", true, "[#870](https://github.com/madsmtm/objc2/pull/870)"},
	{"eclipse-iceoryx/iceoryx2-go", "#1", "Official Go bindings, step 1", true, "merged Step 1"},
	{"GitoxideLabs/gitoxide", "#3242", "Report cancelled status scans", true, "merged [PR #3242]"},
	{"eclipse-iceoryx/iceoryx2-go", "#8", "Publish-subscribe, step 2", false, "opened Step 2"},
}

// upstream draws the pull requests as branches joining one trunk.
func upstream(p palette) string {
	const rowH = 62
	h := 40 + len(contributions)*rowH
	var b strings.Builder
	fmt.Fprintf(&b, `<path d="M40 24V%d" stroke="%s" stroke-width="3" stroke-linecap="round"/>`+"\n", h-24, p.line)
	for i, c := range contributions {
		y := 28 + i*rowH
		status, dash, fill := "Merged", "", p.accent
		if !c.merged {
			status, dash, fill = "Open", ` stroke-dasharray="5 5"`, p.bg
		}
		fmt.Fprintf(&b, `<path d="M72 %dC72 %d 40 %d 40 %d" fill="none" stroke="%s" stroke-width="2"%s/>
<circle cx="72" cy="%d" r="7" fill="%s" stroke="%s" stroke-width="2"/>
<text x="96" y="%d" font-size="18" font-weight="600">%s <tspan class="m" font-weight="400">%s</tspan></text>
<text x="96" y="%d" font-size="16" class="m">%s</text>
<text x="572" y="%d" font-size="16" text-anchor="end">%s</text>
`, y+16, y+34, y+22, y+42, p.accent, dash, y+16, fill, p.accent,
			y+18, escape(c.repo), escape(c.ref), y+40, escape(c.detail), y+40, status)
	}
	return svg(p, 600, h, "Upstream pull requests: four merged, one open", "", b.String())
}

type speedup struct {
	project, what, baseline string
	low, high               float64
	label, proof            string
}

var speedups = []speedup{
	{"tessl", "EmbedGemma 2 inference", "PyTorch MPS", 3.06, 4.37, "3.06–4.37×", "3.06–4.37× faster bf16 inference"},
	{"tessl", "TimesFM 3 forecasting", "PyTorch MPS", 4.3, 4.3, "4.3×", "forecasting **4.3× faster** than PyTorch MPS"},
	{"tessl", "SentencePiece tokenizing", "HF tokenizers", 2.2, 3.7, "2.2–3.7×", "SentencePiece BPE **2.2–3.7×** faster"},
	{"DevMap", "Cold index", "four graph tools", 1.6, 21, "1.6–21×", "1.6–21× faster cold index"},
	{"DevMap", "Unchanged-tree refresh", "four graph tools", 2.2, 107, "2.2–107×", "2.2–107× faster unchanged-tree refresh"},
}

const speedupMax = 200

// speedupX places a ratio on the log axis that starts at 1×, meaning parity.
func speedupX(v float64) float64 { return 28 + 544*math.Log(v)/math.Log(speedupMax) }

// speedupChart draws measured ranges against other tools on one log axis.
func speedupChart(p palette) string {
	const rowH = 74
	bottom := 22 + len(speedups)*rowH
	var b strings.Builder
	for _, v := range []float64{1, 3, 10, 30, 100} {
		anchor := "middle"
		if v == 1 {
			anchor = "start"
		}
		fmt.Fprintf(&b, `<path d="M%.1f 20V%d" stroke="%s"/><text x="%.1f" y="%d" font-size="16" text-anchor="%s" class="m">%.0f×</text>`+"\n",
			speedupX(v), bottom, p.track, speedupX(v), bottom+22, anchor, v)
	}
	for i, s := range speedups {
		y := 24 + i*rowH
		x, w := speedupX(s.low), speedupX(s.high)-speedupX(s.low)
		if w < 10 { // A single value is a dot centered on it.
			x, w = x-5, 10
		}
		// Labels sit on a card-colored outline so gridlines do not cut them.
		fmt.Fprintf(&b, `<g style="paint-order:stroke;stroke:%s;stroke-width:5px;stroke-linejoin:round"><text x="28" y="%d" font-size="17" font-weight="600">%s <tspan font-weight="400">%s</tspan></text>
<text x="572" y="%d" font-size="17" text-anchor="end" style="font-family:%s">%s</text>
<text x="28" y="%d" font-size="16" class="m">vs %s</text></g>
<rect x="%.1f" y="%d" width="%.1f" height="10" rx="5" fill="%s"/>
`, p.bg, y+16, escape(s.project), escape(s.what), y+16, mono, s.label, y+37, escape(s.baseline), x, y+46, w, p.accent)
	}
	fmt.Fprintf(&b, `<text x="28" y="%d" font-size="16" class="m">Times faster, log scale. 1× is parity.</text>`+"\n", bottom+50)
	return svg(p, 600, bottom+68, "Measured speedup ranges against other tools", "", b.String())
}

// tokenSteps is the MANVI study's path from baseline to result. The parts are
// rounded separately in the source, so they may miss the total by one.
var tokenSteps = struct{ before, batching, scripting, after int }{245117, 69721, 64774, 110621}

func thousands(n int) string { return fmt.Sprintf("%d,%03d", n/1000, n%1000) }

// waterfall shows which change removed which input tokens.
func waterfall(p palette) string {
	t := tokenSteps
	scale := 544 / float64(t.before)
	rows := []struct {
		label, value string
		start, size  int
		total        bool
	}{
		{"Baseline", thousands(t.before), 0, t.before, true},
		{"Read-only batching", "−" + thousands(t.batching), t.before - t.batching, t.batching, false},
		{"Starlark scripting", "−" + thousands(t.scripting), t.after, t.scripting, false},
		{"Both together", thousands(t.after), 0, t.after, true},
	}
	var b strings.Builder
	for i, r := range rows {
		y := 24 + i*60
		paint := fmt.Sprintf(`fill="%s"`, p.accent)
		if !r.total { // Removed tokens are outlined, so shape carries the meaning too.
			paint = fmt.Sprintf(`fill="%s" stroke="%s" stroke-dasharray="4 4"`, p.track, p.accent)
		}
		fmt.Fprintf(&b, `<text x="28" y="%d" font-size="18" font-weight="600">%s</text><text x="572" y="%d" font-size="18" text-anchor="end" style="font-family:%s">%s</text>
<rect x="%.1f" y="%d" width="%.1f" height="16" rx="3" %s/>
`, y+16, escape(r.label), y+16, mono, r.value, 28+float64(r.start)*scale, y+26, float64(r.size)*scale, paint)
	}
	fmt.Fprintf(&b, `<text x="28" y="278" font-size="16" class="m">Input tokens per unit. Dashed: tokens removed.</text>`+"\n")
	return svg(p, 600, 298, "MANVI input tokens per unit, from "+thousands(t.before)+" to "+thousands(t.after), "", b.String())
}

// litqa holds the public LitQA2 run: every question is in exactly one group.
var litqa = struct{ questions, answered, correct int }{199, 87, 85}

// answers draws one mark per question.
func answers(p palette) string {
	const cols, pitch = 25, 22
	q := litqa
	wrong, abstained := q.answered-q.correct, q.questions-q.answered
	var b strings.Builder
	for i := range q.questions {
		x, y := 36+i%cols*pitch, 34+i/cols*pitch
		switch {
		case i < q.correct:
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="8" fill="%s"/>`+"\n", x, y, p.accent)
		case i < q.answered:
			fmt.Fprintf(&b, `<path d="M%d %dl12 12m0-12l-12 12" stroke="%s" stroke-width="3"/>`+"\n", x-6, y-6, p.text)
		default:
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="7" fill="none" stroke="%s" stroke-width="1.5"/>`+"\n", x, y, p.line)
		}
	}
	fmt.Fprintf(&b, `<circle cx="36" cy="231" r="8" fill="%s"/><text x="54" y="237" font-size="18">%d correct</text>
<path d="M188 225l12 12m0-12l-12 12" stroke="%s" stroke-width="3"/><text x="212" y="237" font-size="18">%d wrong</text>
<circle cx="324" cy="231" r="7" fill="none" stroke="%s" stroke-width="1.5"/><text x="342" y="237" font-size="18">%d declined to answer</text>
<text x="28" y="268" font-size="16" class="m">ScholarLM on the %d public LitQA2 questions, no papers supplied</text>
`, p.accent, q.correct, p.text, wrong, p.line, abstained, q.questions)
	return svg(p, 600, 290, fmt.Sprintf("ScholarLM on LitQA2: %d correct, %d wrong, %d declined", q.correct, wrong, abstained), "", b.String())
}

// role dates come from the published CV. Months count from August 2023.
type role struct {
	title, place, dates string
	start, end          int
}

const timelineMonths = 41 // August 2023 to January 2027

var roles = []role{
	{"Associate Researcher", "Adidas Center, ASU", "2023–2025", 0, 21},
	{"M.S. Biomedical Engineering", "ASU", "Dec 2024", 16, 16},
	{"Research Assistant", "Texas Tech Health Sciences", "2025–2026", 21, 30},
	{"Founder", "ScholarLM", "2025–now", 25, timelineMonths},
}

func timeline(p palette) string {
	const rowH = 58
	x := func(m int) float64 { return 28 + 544*float64(m)/timelineMonths }
	bottom := 18 + len(roles)*rowH
	var b strings.Builder
	for _, y := range []struct{ month, year int }{{5, 2024}, {17, 2025}, {29, 2026}} {
		fmt.Fprintf(&b, `<path d="M%.1f 18V%d" stroke="%s"/><text x="%.1f" y="%d" font-size="16" text-anchor="middle" class="m">%d</text>`+"\n",
			x(y.month), bottom, p.track, x(y.month), bottom+22, y.year)
	}
	for i, r := range roles {
		y := 20 + i*rowH
		fmt.Fprintf(&b, `<g style="paint-order:stroke;stroke:%s;stroke-width:5px;stroke-linejoin:round"><text x="28" y="%d" font-size="17" font-weight="600">%s <tspan class="m" font-weight="400">%s</tspan></text>
<text x="572" y="%d" font-size="16" text-anchor="end" class="m">%s</text></g>
`, p.bg, y+16, escape(r.title), escape(r.place), y+16, r.dates)
		switch {
		case r.start == r.end:
			fmt.Fprintf(&b, `<path d="M%.1f %dl9 9l-9 9l-9-9Z" fill="%s"/>`+"\n", x(r.start), y+24, p.accent)
		case r.end == timelineMonths: // Ongoing: the bar ends in an arrow.
			fmt.Fprintf(&b, `<path d="M%.1f %dH560L572 %dL560 %dH%.1fZ" fill="%s"/>`+"\n", x(r.start), y+27, y+33, y+39, x(r.start), p.accent)
		default:
			fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="%.1f" height="12" rx="3" fill="%s"/>`+"\n", x(r.start), y+27, x(r.end)-x(r.start), p.accent)
		}
	}
	return svg(p, 600, bottom+38, "Career timeline, 2023 to now", "", b.String())
}

type step struct{ project, today, next, proof string }

var roadmap = []step{
	{"Lappi", "Main campaign on PyTorch", "Trained and served on my stack", "Train and serve Lappi on my own stack."},
	{"ojas", "Reads the hardware plan", "Routes work across CPU and GPU", "Routing work between CPU and Metal from that plan is next."},
	{"BINN", "Pinned to tessl 0.1.4", "Read-out on current kernels", "pinned to `0.1.4`"},
	{"DevMap", "Powers separate workflows", "One shared graph and policy layer", "One shared code-graph and policy substrate."},
}

func roadmapChart(p palette) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<defs><marker id="a" viewBox="0 0 8 8" refX="7.5" refY="4" markerWidth="9" markerHeight="9" markerUnits="userSpaceOnUse" orient="auto"><path d="M0 0L8 4L0 8Z" fill="%s"/></marker></defs>
<text x="28" y="38" font-size="16" class="m">Today</text><text x="312" y="38" font-size="16" class="m">Next</text>
`, p.accent)
	for i, s := range roadmap {
		y := 52 + i*80
		fmt.Fprintf(&b, `<rect x="16" y="%d" width="252" height="66" rx="8" fill="%s"/>
<text x="28" y="%d" font-size="18" font-weight="600">%s</text><text x="28" y="%d" font-size="16" class="m">%s</text>
<path d="M268 %dH300" stroke="%s" stroke-width="2" marker-end="url(#a)"/>
<rect x="300" y="%d" width="284" height="66" rx="8" fill="none" stroke="%s" stroke-width="1.5" stroke-dasharray="6 5"/>
<text x="312" y="%d" font-size="16">%s</text>
`, y, p.band, y+28, escape(s.project), y+51, escape(s.today), y+33, p.accent, y, p.accent, y+39, escape(s.next))
	}
	return svg(p, 600, 52+len(roadmap)*80+2, "Where the stack goes next: four directions", "", b.String())
}

// claims lists the README text behind every graphic except the results panel
// and stack map, which have their own tests.
func claims() []claim {
	var cs []claim
	for _, c := range contributions {
		cs = append(cs, claim{"Upstream", c.proof}, claim{"Upstream", c.repo}, claim{"Upstream", c.ref})
	}
	for _, s := range speedups {
		cs = append(cs, claim{"Measured", s.proof})
	}
	t, q := tokenSteps, litqa
	cs = append(cs,
		claim{"Measured", thousands(t.before) + " → " + thousands(t.after)},
		claim{"Measured", "−" + thousands(t.batching) + "** tokens/unit"},
		claim{"Measured", "a further **−" + thousands(t.scripting) + "**"},
		claim{"Measured", fmt.Sprintf("(`%d/%d`) precision on public LitQA2", q.correct, q.answered)},
		claim{"Measured", fmt.Sprintf("(`%d` questions", q.questions)},
		claim{"Measured", fmt.Sprintf("`%.1f%%` abstention", 100*float64(q.questions-q.answered)/float64(q.questions))},
		claim{"At a glance", "Adidas Center for Engagement Science (ASU, 2023–2025)"},
		claim{"At a glance", "Texas Tech University Health Sciences Center"},
		claim{"At a glance", "M.S. Biomedical Engineering, Arizona State University (2024)"},
	)
	for _, k := range peaks {
		cs = append(cs, claim{"Measured", k.proof})
	}
	for _, c := range cards {
		cs = append(cs, claim{c.section, c.proof})
	}
	for _, s := range roadmap {
		cs = append(cs, claim{"Where the stack goes next", s.proof})
	}
	return cs
}
