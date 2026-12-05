package prompt

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const samplePuzzleHTML = `<!DOCTYPE html>
<html>
<body>
<main>
<article class="day-desc">
<h2>--- Day 18: Settlers of The North Pole ---</h2>
<p>On the outskirts of the North Pole base construction project, many elves are collecting <a href="/2018/day/17">lumber</a>.</p>
<p>The area is <em>10 acres</em> by <code>10</code> acres:</p>
<pre><code>.#.#...|#.
.....#|##|</code></pre>
<ul>
<li>Open ground becomes trees if <code>3</code> or more adjacent acres contain trees.</li>
<li>Trees become a lumberyard if <em>3 or more</em> adjacent acres contain lumberyards.</li>
</ul>
</article>
<article class="day-desc">
<h2 id="part2">--- Part Two ---</h2>
<p>This important natural resource will need to last for at least <code>1000000000</code> minutes.</p>
</article>
</main>
</body>
</html>`

func TestExtractArticles(t *testing.T) {
	mdAll, err := ExtractArticles([]byte(samplePuzzleHTML), 0, false)
	if err != nil {
		t.Fatalf("ExtractArticles all failed: %v", err)
	}

	checks := []string{
		"## --- Day 18: Settlers of The North Pole ---",
		"[lumber](https://adventofcode.com/2018/day/17)",
		"**10 acres**",
		"`10`",
		"```\n.#.#...|#.\n.....#|##|\n```",
		"- Open ground becomes trees if `3` or more adjacent acres contain trees.",
		"---",
		"## --- Part Two ---",
		"`1000000000`",
	}
	for _, want := range checks {
		if !strings.Contains(mdAll, want) {
			t.Errorf("expected %q in rendered markdown:\n%s", want, mdAll)
		}
	}

	mdPart1, err := ExtractArticles([]byte(samplePuzzleHTML), 1, false)
	if err != nil {
		t.Fatalf("ExtractArticles part 1 failed: %v", err)
	}
	if strings.Contains(mdPart1, "Part Two") {
		t.Errorf("expected part 1 only, got:\n%s", mdPart1)
	}

	mdPart2, err := ExtractArticles([]byte(samplePuzzleHTML), 2, false)
	if err != nil {
		t.Fatalf("ExtractArticles part 2 failed: %v", err)
	}
	if !strings.Contains(mdPart2, "Part Two") || strings.Contains(mdPart2, "Settlers") {
		t.Errorf("expected part 2 only, got:\n%s", mdPart2)
	}

	rawHTML, err := ExtractArticles([]byte(samplePuzzleHTML), 1, true)
	if err != nil {
		t.Fatalf("ExtractArticles raw failed: %v", err)
	}
	if !strings.Contains(rawHTML, `<article class="day-desc">`) {
		t.Errorf("expected raw article HTML, got:\n%s", rawHTML)
	}

	part1OnlyHTML := `<main><article class="day-desc"><h2>--- Day 18 ---</h2><p>Only part 1.</p></article></main>`
	if _, err := ExtractArticles([]byte(part1OnlyHTML), 2, false); err == nil {
		t.Fatal("expected error when requesting locked part 2")
	}
}

func TestRunDayStdoutAndFileSkipOverride(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/2018/day/18" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(samplePuzzleHTML))
	}))
	defer server.Close()

	// Stdout output mode.
	var buf bytes.Buffer
	err := RunDay(context.Background(), 2018, 18, "", Options{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Writer:     &buf,
	})
	if err != nil {
		t.Fatalf("RunDay stdout failed: %v", err)
	}
	if !strings.Contains(buf.String(), "## --- Day 18: Settlers of The North Pole ---") {
		t.Fatalf("unexpected stdout output:\n%s", buf.String())
	}

	// File output mode + skip-existing + override-existing.
	outFile := filepath.Join(t.TempDir(), "2018", "day18.md")
	opts := Options{
		BaseURL:       server.URL,
		SessionCookie: "secret",
		HTTPClient:    server.Client(),
	}
	if err := RunDay(context.Background(), 2018, 18, outFile, opts); err != nil {
		t.Fatalf("RunDay file failed: %v", err)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected 2 requests, got %d", requests.Load())
	}

	if err := os.WriteFile(outFile, []byte("keep-prompt"), 0644); err != nil {
		t.Fatalf("write sentinel: %v", err)
	}
	if err := RunDay(context.Background(), 2018, 18, outFile, opts); err != nil {
		t.Fatalf("RunDay skip failed: %v", err)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected skip to make 0 new requests, got %d", requests.Load())
	}
	got, _ := os.ReadFile(outFile)
	if string(got) != "keep-prompt" {
		t.Fatalf("expected sentinel preserved, got %q", string(got))
	}

	opts.OverrideExisting = true
	if err := RunDay(context.Background(), 2018, 18, outFile, opts); err != nil {
		t.Fatalf("RunDay override failed: %v", err)
	}
	if requests.Load() != 3 {
		t.Fatalf("expected 3 total requests, got %d", requests.Load())
	}
	got, _ = os.ReadFile(outFile)
	if !strings.Contains(string(got), "Settlers of The North Pole") {
		t.Fatalf("expected overwritten prompt, got %q", string(got))
	}
}

func TestRunBulk(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(samplePuzzleHTML))
	}))
	defer server.Close()

	outDir := filepath.Join(t.TempDir(), "2018")
	if err := os.MkdirAll(outDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "day19.md"), []byte("existing"), 0644); err != nil {
		t.Fatalf("write sentinel: %v", err)
	}

	err := RunBulk(context.Background(), 2018, []int{18, 19, 20}, outDir, Options{
		BaseURL:       server.URL,
		SessionCookie: "secret",
		HTTPClient:    server.Client(),
	})
	if err != nil {
		t.Fatalf("RunBulk failed: %v", err)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected 2 requests (day19 skipped), got %d", requests.Load())
	}
	for _, name := range []string{"day18.md", "day19.md", "day20.md"} {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Fatalf("expected %s: %v", name, err)
		}
	}
}

func TestInspectHTMLAndSaveMarkdown(t *testing.T) {
	p1Only := []byte(`<main><article class="day-desc"><h2>--- Day 1 ---</h2><p>Part 1</p></article></main>`)
	st1, err := InspectHTML(p1Only)
	if err != nil {
		t.Fatalf("InspectHTML p1Only: %v", err)
	}
	if st1.Part2Unlocked || st1.BothComplete {
		t.Fatalf("unexpected status for p1Only: %+v", st1)
	}

	p2Open := []byte(`<main>
		<article class="day-desc"><h2>--- Day 1 ---</h2><p>Part 1</p></article>
		<article class="day-desc"><h2 id="part2">--- Part Two ---</h2><p>Part 2</p></article>
	</main>`)
	st2, err := InspectHTML(p2Open)
	if err != nil {
		t.Fatalf("InspectHTML p2Open: %v", err)
	}
	if !st2.Part2Unlocked || st2.BothComplete {
		t.Fatalf("unexpected status for p2Open: %+v", st2)
	}

	bothDone := []byte(`<main>
		<article class="day-desc"><h2>--- Day 1 ---</h2><p>Part 1</p></article>
		<article class="day-desc"><h2 id="part2">--- Part Two ---</h2><p>Part 2</p></article>
		<p class="day-success">Both parts of this puzzle are complete! They provide two gold stars: **</p>
	</main>`)
	st3, err := InspectHTML(bothDone)
	if err != nil {
		t.Fatalf("InspectHTML bothDone: %v", err)
	}
	if !st3.Part2Unlocked || !st3.BothComplete {
		t.Fatalf("unexpected status for bothDone: %+v", st3)
	}

	target := filepath.Join(t.TempDir(), "2018", "day18.md")
	if err := SaveMarkdown("## --- Day 18 ---", target, 2018, 18); err != nil {
		t.Fatalf("SaveMarkdown failed: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("reading saved markdown: %v", err)
	}
	if string(got) != "## --- Day 18 ---\n" {
		t.Fatalf("got %q", string(got))
	}
}

