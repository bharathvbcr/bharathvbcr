package main

import (
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func readme(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// between returns the text between two markers, failing if either is missing.
func between(t *testing.T, s, start, end string) string {
	t.Helper()
	_, rest, ok := strings.Cut(s, start)
	if !ok {
		t.Fatalf("README has no %q", start)
	}
	body, _, ok := strings.Cut(rest, end)
	if !ok {
		t.Fatalf("README has no %q after %q", end, start)
	}
	return body
}

func TestCommittedAssetsAreCurrentAndLinked(t *testing.T) {
	files, err := render()
	if err != nil {
		t.Fatal(err)
	}
	doc := readme(t)
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join("../../assets", name))
		if err != nil {
			t.Errorf("%v (run go run .)", err)
		} else if string(got) != want {
			t.Errorf("%s is stale: run go run .", name)
		}
		if !strings.Contains(doc, "assets/"+name) {
			t.Errorf("README does not use %s", name)
		}
	}
}

func TestAssetsAreSelfContainedXML(t *testing.T) {
	files, err := render()
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		d := xml.NewDecoder(strings.NewReader(body))
		for {
			if _, err := d.Token(); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		rest := strings.Replace(body, `xmlns="http://www.w3.org/2000/svg"`, "", 1)
		for _, bad := range []string{"<script", "http:", "https:", "@import", "<animate"} {
			if strings.Contains(rest, bad) {
				t.Errorf("%s contains %q", name, bad)
			}
		}
	}
}

func TestResultsMatchMeasuredTable(t *testing.T) {
	table := between(t, readme(t), "\n## Measured\n", "\n## ")
	rs, err := loadResults()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		row := between(t, table, "\n| **["+r.Project+"](", "\n")
		found := false
		for rest := row; !found; {
			i := strings.Index(rest, r.figure())
			if i < 0 {
				break
			}
			// Reject a match inside a longer number, such as 125.19.
			found = i == 0 || !strings.ContainsRune("0123456789.,", rune(rest[i-1]))
			rest = rest[i+1:]
		}
		if !found {
			t.Errorf("%s: %q is not in its Measured row", r.Project, r.figure())
		}
	}
}

func TestResultsAltTextMatches(t *testing.T) {
	alt := between(t, readme(t), `<img src="assets/results-dark.svg" alt="`, `"`)
	rs, err := loadResults()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		want := strings.TrimSpace(r.Before + " to " + r.After + " " + r.Unit)
		if !strings.Contains(alt, " "+want) {
			t.Errorf("%s: alt text lacks %q", r.Project, want)
		}
	}
}

func TestClaimsAreInReadme(t *testing.T) {
	doc := readme(t)
	for _, c := range claims() {
		if !strings.Contains(between(t, doc, "\n## "+c.section+"\n", "\n## "), c.text) {
			t.Errorf("%s no longer says %q", c.section, c.text)
		}
	}
}

// The timeline, waterfall and speedup labels are drawn from separate numbers,
// so check they agree with each other.
func TestChartNumbersAgree(t *testing.T) {
	s := tokenSteps
	if d := s.before - s.batching - s.scripting - s.after; d < -1 || d > 1 {
		t.Errorf("token steps miss the total by %d", d)
	}
	for _, s := range speedups {
		want := strconv.FormatFloat(s.low, 'f', -1, 64)
		if s.high != s.low {
			want += "–" + strconv.FormatFloat(s.high, 'f', -1, 64)
		}
		if s.label != want+"×" {
			t.Errorf("%s: label %q, bar %s×", s.what, s.label, want)
		}
		if s.low < 1 || s.high < s.low || s.high > speedupMax {
			t.Errorf("%s: %v to %v is off the axis", s.what, s.low, s.high)
		}
	}
	for _, r := range roles {
		if r.start < 0 || r.end < r.start || r.end > timelineMonths {
			t.Errorf("%s is off the timeline", r.title)
		}
	}
}

func TestCardsMatchTheirProof(t *testing.T) {
	doc := readme(t)
	for _, c := range cards {
		if strings.ContainsAny(c.headline, "0123456789") && !strings.Contains(c.proof, c.headline) {
			t.Errorf("%s: headline %q is not in its proof", c.name, c.headline)
		}
		if !strings.Contains(doc, "assets/card-"+c.id+"-dark.svg\" alt=\""+escape(c.alt())+"\"") {
			t.Errorf("%s: README alt text differs from the card", c.name)
		}
		if glyph(themes[0], c.layer) == "" {
			t.Errorf("%s: no symbol for layer %q", c.name, c.layer)
		}
	}
}

func TestMemoryFiguresMatchTheirProof(t *testing.T) {
	for _, k := range peaks {
		for _, v := range []string{k.before, k.after, k.beforeUnit, k.afterUnit} {
			if !strings.Contains(k.proof, v) {
				t.Errorf("%s: %q is not in its proof", k.what, v)
			}
		}
	}
	if got, err := gigabytes("1,000", "MiB"); err != nil || got != 1.048576 {
		t.Errorf("1,000 MiB = %v GB, %v", got, err)
	}
	for _, bad := range [][2]string{{"", "GB"}, {"-1", "GB"}, {"NaN", "GB"}, {"1", "MB"}} {
		if got, err := gigabytes(bad[0], bad[1]); err == nil {
			t.Errorf("%v: got %v, want an error", bad, got)
		}
	}
}

func TestTechAltTextMatches(t *testing.T) {
	if !strings.Contains(readme(t), "assets/tech-dark.svg\" alt=\""+techAlt()+"\"") {
		t.Errorf("README alt text should be %q", techAlt())
	}
}

func TestStripsSitAboveTheirHeadings(t *testing.T) {
	doc := readme(t)
	for _, s := range strips {
		_, after, ok := strings.Cut(doc, "assets/strip-"+s.name+"-dark.svg\" alt=")
		if !ok {
			t.Errorf("README has no %s strip", s.name)
			continue
		}
		_, after, _ = strings.Cut(after, "\n\n")
		if !strings.HasPrefix(after, s.heading+"\n") {
			t.Errorf("%s strip is not directly above %q", s.name, s.heading)
		}
	}
}

// pathEnds returns the first and last points of an absolute M/C/Q/H/V path.
func pathEnds(t *testing.T, d string) (first, last [2]int) {
	t.Helper()
	for i, m := range regexp.MustCompile(`([A-Z])([^A-Z]*)`).FindAllStringSubmatch(d, -1) {
		var v []int
		for _, f := range strings.Fields(m[2]) {
			n, err := strconv.Atoi(f)
			if err != nil {
				t.Fatalf("path %q: %v", d, err)
			}
			v = append(v, n)
		}
		switch {
		case m[1] == "H" && len(v) == 1:
			last[0] = v[0]
		case m[1] == "V" && len(v) == 1:
			last[1] = v[0]
		case strings.Contains("MCQ", m[1]) && len(v) >= 2:
			last = [2]int{v[len(v)-2], v[len(v)-1]}
		default:
			t.Fatalf("path %q: unsupported segment %q", d, m[0])
		}
		if i == 0 {
			first = last
		}
	}
	return first, last
}

// The Mermaid test covers which edges exist; this one covers where they are drawn.
func TestStackPathsTouchTheirNodes(t *testing.T) {
	byID := map[string]node{}
	for _, n := range nodes {
		byID[n.id] = n
	}
	onBorder := func(p [2]int, id string) bool {
		n, ok := byID[id]
		top := 16 + n.band*bandPitch + nodeOffset
		inX, inY := p[0] >= n.x && p[0] <= n.x+n.w, p[1] >= top && p[1] <= top+nodeH
		return ok && inX && inY && (p[0] == n.x || p[0] == n.x+n.w || p[1] == top || p[1] == top+nodeH)
	}
	for _, e := range edges {
		first, last := pathEnds(t, e.path)
		if !onBorder(first, e.from) {
			t.Errorf("%s to %s starts at %v, off %s", e.from, e.to, first, e.from)
		}
		if !onBorder(last, e.to) {
			t.Errorf("%s to %s ends at %v, off %s", e.from, e.to, last, e.to)
		}
	}
}

func TestStackMatchesMermaid(t *testing.T) {
	src := between(t, readme(t), "```mermaid\n", "\n```")
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\s+(\w+)\["`).FindAllStringSubmatch(src, -1) {
		ids[m[1]] = true
	}
	want := map[edge]bool{}
	arrow := regexp.MustCompile(`^\s*(\w+)\s+(-->|-\.->)(?:\|[^|]*\|)?\s*(\w+)\s*$`)
	for line := range strings.Lines(src) {
		if !strings.Contains(line, "->") {
			continue
		}
		m := arrow.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("cannot parse Mermaid edge %q", line)
		}
		want[edge{from: m[1], to: m[3], optional: m[2] == "-.->"}] = true
	}
	if len(ids) == 0 || len(want) == 0 {
		t.Fatal("parsed no Mermaid nodes or edges")
	}
	for _, n := range nodes {
		if !ids[n.id] {
			t.Errorf("node %s is not in Mermaid", n.id)
		}
		delete(ids, n.id)
	}
	for id := range ids {
		t.Errorf("node %s is missing from the map", id)
	}
	for _, e := range edges {
		k := edge{from: e.from, to: e.to, optional: e.optional}
		if !want[k] {
			t.Errorf("edge %+v is not in Mermaid, or is drawn twice", k)
		}
		delete(want, k)
	}
	for e := range want {
		t.Errorf("edge %+v is missing from the map", e)
	}
}

func TestRemainingRejectsBadFigures(t *testing.T) {
	for _, r := range []result{
		{Before: "", After: "1"}, {Before: "1", After: "2"}, {Before: "2", After: "0"},
		{Before: "NaN", After: "1"}, {Before: "2", After: "x"},
	} {
		if share, err := r.remaining(); err == nil {
			t.Errorf("%+v: got share %v, want an error", r, share)
		}
	}
}
