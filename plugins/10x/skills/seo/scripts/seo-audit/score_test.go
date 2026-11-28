package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type scoredOutput struct {
	Findings     []finding     `json:"findings"`
	Score        score         `json:"score"`
	Improvements []improvement `json:"improvements"`
}

func runJSON(t *testing.T, args ...string) (scoredOutput, int, []byte) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(append([]string{"-json"}, args...), &out, &errOut, nil)
	var got scoredOutput
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("exit %d, stderr %s: %v", code, errOut.String(), err)
	}
	return got, code, out.Bytes()
}

// cleanSite copies testdata/clean into a temp dir with enough body text to
// clear content-amount, then applies edit to its index.html.
func cleanSite(t *testing.T, edit func(string) string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/clean")); err != nil {
		t.Fatal(err)
	}
	index := filepath.Join(dir, "index.html")
	src, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	body := "<p>" + strings.Repeat("content ", 500) + "</p>\n</body>"
	html := edit(strings.Replace(string(src), "</body>", body, 1))
	if err := os.WriteFile(index, []byte(html), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestScoreJourneyCleanThenBrokenTitle(t *testing.T) {
	const title = "<title>Clean fixture page with a sensible title length</title>"
	clean, code, _ := runJSON(t, "-base-url", "https://clean.example", cleanSite(t, func(s string) string { return s }))
	if code != 0 || clean.Score.Overall != 100 || clean.Score.Grade != "A" || clean.Score.Capped || len(clean.Improvements) != 0 {
		t.Fatalf("clean site: exit %d, score %+v, improvements %+v", code, clean.Score, clean.Improvements)
	}
	tests := []struct {
		name, replacement, check, level string
		wantCode                        int
	}{
		{"title removed", "", "title", "FAIL", 1},
		{"title too short", "<title>Clean</title>", "title-length", "WARN", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := cleanSite(t, func(s string) string { return strings.Replace(s, title, tt.replacement, 1) })
			got, code, _ := runJSON(t, "-base-url", "https://clean.example", dir)
			if code != tt.wantCode {
				t.Errorf("exit %d, want %d", code, tt.wantCode)
			}
			if got.Score.Overall >= 100 {
				t.Fatalf("score did not drop: %+v", got.Score)
			}
			if len(got.Improvements) == 0 {
				t.Fatal("no improvement listed")
			}
			first := got.Improvements[0]
			if first.Check != tt.check || first.Level != tt.level || first.Effort != 1 || first.Affected != 1 {
				t.Errorf("first improvement %+v, want %s %s effort 1", first, tt.check, tt.level)
			}
			if math.Abs(first.Gain-(100-got.Score.Overall)) > 0.1 {
				t.Errorf("gain %.1f, want 100 - %.1f", first.Gain, got.Score.Overall)
			}
		})
	}
}

func TestScoreCleanFixture(t *testing.T) {
	got, code, _ := runJSON(t, "-base-url", "https://clean.example", "testdata/clean")
	if code != 0 || got.Score.Grade != "A" || got.Score.Overall != 99.6 {
		t.Errorf("exit %d, score %+v", code, got.Score)
	}
	if len(got.Improvements) != 1 || got.Improvements[0].Check != "content-amount" {
		t.Errorf("improvements %+v, want content-amount only", got.Improvements)
	}
}

func TestScoreFormula(t *testing.T) {
	onPageChecks := 0
	for _, c := range scoredChecks {
		if c.category == onPageCat && c.target != remoteOnly {
			onPageChecks++
		}
	}
	page := func(check, level, where string) finding { return finding{Check: check, Level: level, Where: where} }
	tests := []struct {
		name     string
		pages    int
		findings []finding
		penalty  float64
	}{
		{"no finding", 5, nil, 0},
		{"info is not scored", 5, []finding{page("title-length", "INFO", "site")}, 0},
		{"one fail page of five", 5, []finding{page("title", "FAIL", "/a")}, 2.0 / 7},
		{"one warn page of five", 5, []finding{page("title-length", "WARN", "/a")}, 0.4 * 2 / 7},
		{"same page counted once", 5, []finding{page("h1", "FAIL", "/a"), page("h1", "FAIL", "/a")}, 2.0 / 7},
		{"fail and warn add up", 1, []finding{page("h1", "FAIL", "/a"), page("h1", "WARN", "/a")}, 1.4 * 2 / 3},
		{"penalty capped at one", 1, []finding{page("h1", "FAIL", "site"), page("h1", "WARN", "site")}, 1},
		{"site level is binary", 50, []finding{page("content-amount", "WARN", "site")}, 0.4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, cats := scoring{pages: tt.pages}.overall(tt.findings)
			want := 100 * (1 - tt.penalty/float64(onPageChecks))
			for _, c := range cats {
				if c.Name == onPageCat && math.Abs(c.Score-want) > 1e-9 {
					t.Errorf("On-Page %.4f, want %.4f", c.Score, want)
				}
			}
		})
	}
}

func TestScoreCategories(t *testing.T) {
	_, _, local := scoring{pages: 1}.overall(nil)
	_, _, remote := scoring{pages: 1, remote: true}.overall(nil)
	if len(local) != 6 || len(remote) != 7 {
		t.Errorf("got %d local and %d remote categories, want 6 (no Security) and 7", len(local), len(remote))
	}
	for _, c := range local {
		if c.Name == security {
			t.Error("Security has no applicable check on a directory audit")
		}
	}
	one := scoring{pages: 5}.score([]finding{{Check: "title", Level: "FAIL", Where: "/a"}})
	if one.Overall < 99 || one.Grade != "A" {
		t.Errorf("one bad page of five: %+v", one)
	}
}

func TestScoreCaps(t *testing.T) {
	const home = "https://x.example/"
	tests := []struct {
		name   string
		f      finding
		capped bool
	}{
		{"ssl fail", finding{Check: "ssl", Level: "FAIL", Where: "site"}, true},
		{"https redirect fail", finding{Check: "https-redirect", Level: "FAIL", Where: "site"}, true},
		{"robots disallows all", finding{Check: "robots-txt", Level: "FAIL", Message: msgDisallowAll, Where: "site"}, true},
		{"noindex home", finding{Check: "noindex", Level: "INFO", Where: home}, true},
		{"no robots.txt", finding{Check: "robots-txt", Level: "FAIL", Message: "no robots.txt", Where: "site"}, false},
		{"noindex other page", finding{Check: "noindex", Level: "INFO", Where: home + "tags/"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := scoring{pages: 3, remote: true, home: home}
			got := s.score([]finding{tt.f})
			if got.Capped != tt.capped || (tt.capped && (got.Overall != capScore || got.Grade != "F")) {
				t.Fatalf("score %+v, want capped=%v", got, tt.capped)
			}
			if !tt.capped {
				return
			}
			imps := s.improvements([]finding{tt.f})
			if len(imps) != 1 || imps[0].Check != tt.f.Check || imps[0].Gain <= 100-capScore-1 {
				t.Errorf("improvements %+v, want the cap lifted", imps)
			}
		})
	}
}

func TestGrade(t *testing.T) {
	for overall, want := range map[float64]string{100: "A", 90: "A", 89.9: "B", 80: "B", 70: "C", 60: "D", 59.9: "F", 0: "F"} {
		if got := grade(overall); got != want {
			t.Errorf("grade(%v) = %s, want %s", overall, got, want)
		}
	}
}

func TestScoreDeterministic(t *testing.T) {
	args := []string{"-base-url", "https://test.example", "-exclude", "slides/*", "testdata/site"}
	_, _, first := runJSON(t, args...)
	_, _, second := runJSON(t, args...)
	if !bytes.Equal(first, second) {
		t.Error("two runs on the same input differ")
	}
}

func TestScoredChecksCoverFindings(t *testing.T) {
	findings := auditSite(t).findings
	const apex, www = "http://example.test", "http://www.example.test"
	findings = append(findings, redirectAudit(t, apex+"/a", 302,
		map[string]string{"example.test/a": www + "/b", "www.example.test/b": "/c"}, apex+"/").findings...)
	for _, f := range findings {
		if _, ok := scoredChecks[f.Check]; !ok && f.Level != "INFO" {
			t.Errorf("%s %s has no scoredChecks entry", f.Level, f.Check)
		}
	}
	for id, c := range scoredChecks {
		if c.effort < 1 || c.effort > 3 {
			t.Errorf("%s effort %d outside 1..3", id, c.effort)
		}
	}
}
func TestRenderBlockingCSS(t *testing.T) {
	sheets := func(n int, extra string) string {
		return strings.Repeat(`<link rel="stylesheet" href="/s.css">`, n) + extra + "</head>"
	}
	nonBlocking := `<link rel="stylesheet" href="/p.css" media="print"><link rel="preload" as="style" href="/l.css" onload="this.rel='stylesheet'">` +
		`<link rel="stylesheet" href="/d.css" disabled><link rel="stylesheet" href="/m.css" media="(min-width: 60em)">`
	tests := []struct {
		name string
		head string
		want []finding
	}{
		{"twelve plain stylesheets", sheets(12, nonBlocking), []finding{{performance, "render-blocking-css", "WARN", "12 render-blocking stylesheets in <head>", renderBlockingCSSFix, "https://clean.example/"}}},
		{"five stylesheets", sheets(4, `<link rel="stylesheet" href="/a.css" media="screen">`), []finding{{performance, "render-blocking-css", "INFO", "5 render-blocking stylesheets in <head>", renderBlockingCSSFix, "https://clean.example/"}}},
		{"three stylesheets", sheets(3, nonBlocking), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := cleanSite(t, func(s string) string { return strings.Replace(s, "</head>", tt.head, 1) })
			got, _, _ := runJSON(t, "-base-url", "https://clean.example", dir)
			var found []finding
			for _, f := range got.Findings {
				if f.Check == "render-blocking-css" {
					found = append(found, f)
				}
			}
			if !reflect.DeepEqual(found, tt.want) {
				t.Errorf("got %+v\nwant %+v", found, tt.want)
			}
		})
	}
}
func TestBaselineJourney(t *testing.T) {
	const title = "<title>Clean fixture page with a sensible title length</title>"
	dir := cleanSite(t, func(s string) string { return s })
	_, code, raw := runJSON(t, "-base-url", "https://clean.example", dir)
	if code != 0 {
		t.Fatalf("clean run exit %d", code)
	}
	prev := filepath.Join(t.TempDir(), "prev.json")
	if err := os.WriteFile(prev, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	index := filepath.Join(dir, "index.html")
	src, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(index, []byte(strings.Replace(string(src), title, "", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code = run([]string{"-json", "-base-url", "https://clean.example", "-baseline", prev, dir}, &out, &errOut, nil)
	var got struct {
		Baseline baselineDiff `json:"baseline"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("exit %d, stderr %s: %v", code, errOut.String(), err)
	}
	b := got.Baseline
	if code != 1 || b.OverallDelta >= 0 || len(b.Resolved) != 0 {
		t.Errorf("exit %d, baseline %+v, want a negative delta and nothing resolved", code, b)
	}
	if want := []findingKey{{"title", "FAIL", "https://clean.example/"}}; !reflect.DeepEqual(b.New, want) {
		t.Errorf("new %+v, want %+v", b.New, want)
	}
	onPageDelta := false
	for _, c := range b.Categories {
		onPageDelta = onPageDelta || (c.Name == onPageCat && c.Delta < 0)
	}
	if !onPageDelta {
		t.Errorf("categories %+v, want a negative On-Page delta", b.Categories)
	}
	out.Reset()
	run([]string{"-base-url", "https://clean.example", "-baseline", prev, dir}, &out, &bytes.Buffer{}, nil)
	for _, want := range []string{"## Baseline (model 2)", "New (1)", "FAIL title", "Resolved (0)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("text output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestBaselineRefusesOtherModelVersion(t *testing.T) {
	prev := filepath.Join(t.TempDir(), "prev.json")
	if err := os.WriteFile(prev, []byte(`{"findings":[],"score":{"model_version":"1","overall":97}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct{ name, path, wantErr string }{
		{"other model version", prev, "baseline " + prev + " uses score model 1, this run uses model 2: compare only within one model version"},
		{"missing file", prev + ".missing", "baseline:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run([]string{"-baseline", tt.path, "testdata/clean"}, &out, &errOut, nil); code != 2 {
				t.Errorf("exit %d, want 2", code)
			}
			if !strings.Contains(errOut.String(), tt.wantErr) || out.Len() != 0 {
				t.Errorf("stderr %q, stdout %q, want only %q", errOut.String(), out.String(), tt.wantErr)
			}
		})
	}
}

func TestMinScore(t *testing.T) {
	dir := cleanSite(t, func(s string) string {
		return strings.Replace(s, "<title>Clean fixture page with a sensible title length</title>", "<title>Clean</title>", 1)
	})
	tests := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{"no gate", nil, 0},
		{"score above the gate", []string{"-min-score", "90"}, 0},
		{"score below the gate", []string{"-min-score", "100"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := append(append([]string{"-base-url", "https://clean.example"}, tt.args...), dir)
			if code := run(args, &bytes.Buffer{}, &bytes.Buffer{}, nil); code != tt.wantCode {
				t.Errorf("exit %d, want %d", code, tt.wantCode)
			}
		})
	}
}
