// Command seo-audit audits a built site directory, a single HTML file, or a
// live URL for the checks of a SEOptimer-style report: On-Page SEO, Links,
// Usability, Performance, Social, GEO and Technology.
//
//	seo-audit -base-url https://example.com public/
//	seo-audit -max-pages 20 https://example.com
//	seo-audit -json page.html
//
// Exit status: 0 no FAIL finding, 1 at least one FAIL, 2 usage error.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

var rank = map[string]int{"INFO": 0, "WARN": 1, "FAIL": 2}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, &http.Client{Timeout: 20 * time.Second}))
}

// multiFlag collects a repeatable string flag.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func parseArgs(args []string, stderr io.Writer) (options, error) {
	opts := options{}
	fs := flag.NewFlagSet("seo-audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.baseURL, "base-url", "", "public URL of a directory target (canonical, sitemap, hreflang)")
	fs.IntVar(&opts.maxPages, "max-pages", 50, "pages to audit for a URL target: home first, then its sitemap (else linked pages)")
	fs.Var((*multiFlag)(&opts.excludes), "exclude", "skip directory files matching GLOB, relative to the target (repeatable), e.g. 'slides/*'")
	fs.BoolVar(&opts.json, "json", false, "machine-readable output")
	fs.StringVar(&opts.minLevel, "min-level", "INFO", "lowest level shown: INFO, WARN or FAIL")
	fs.StringVar(&opts.baseline, "baseline", "", "previous -json output to compare with (same score model and -min-level)")
	fs.Float64Var(&opts.minScore, "min-score", 0, "also exit 1 when Overall is below this score")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: seo-audit [flags] <dir|file|url> [flags]")
		fs.PrintDefaults()
	}
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return opts, err
		}
		if fs.NArg() == 0 {
			break
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
	if len(positional) != 1 {
		return opts, usageError(fs, "expected exactly one target: built site directory, HTML file, or http(s) URL")
	}
	opts.target = positional[0]
	if _, ok := rank[opts.minLevel]; !ok {
		return opts, usageError(fs, "-min-level must be INFO, WARN or FAIL")
	}
	if opts.minScore < 0 || opts.minScore > 100 {
		return opts, usageError(fs, "-min-score must be between 0 and 100")
	}
	if !isURL(opts.target) {
		if _, err := os.Stat(opts.target); err != nil {
			return opts, usageError(fs, opts.target+" does not exist")
		}
	}
	return opts, nil
}

func usageError(fs *flag.FlagSet, msg string) error {
	fs.Usage()
	return errors.New(msg)
}

// run executes the CLI and returns the exit status.
func run(args []string, stdout, stderr io.Writer, client *http.Client) int {
	opts, err := parseArgs(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "seo-audit: error:", err)
		return 2
	}
	var prev *baseline
	if opts.baseline != "" {
		if prev, err = loadBaseline(opts.baseline); err != nil {
			fmt.Fprintln(stderr, "seo-audit: error:", err)
			return 2
		}
	}
	a := &audit{site: newSite(opts.target, opts.baseURL, client), opts: opts}
	if err := a.run(); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if a.fromSitemap {
		fmt.Fprintf(stderr, "Auditing %d of %d sitemap URLs (use -max-pages 1 for the home page only)\n", len(a.pages), a.discovered)
	}
	scorer := scoring{pages: len(a.pages), discovered: a.discovered, remote: a.site.remote, home: a.site.origin + "/"}
	sc, imps := scorer.score(a.findings), scorer.improvements(a.findings)
	shown := []finding{}
	for _, f := range a.findings {
		if rank[f.Level] >= rank[opts.minLevel] {
			shown = append(shown, f)
		}
	}
	var diff *baselineDiff
	if prev != nil {
		d := compareBaseline(prev, sc, shown)
		diff = &d
	}
	if opts.json {
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(struct {
			Target       *identity     `json:"target,omitempty"`
			Pages        int           `json:"pages"`
			Findings     []finding     `json:"findings"`
			Score        score         `json:"score"`
			Improvements []improvement `json:"improvements"`
			Baseline     *baselineDiff `json:"baseline,omitempty"`
		}{a.identity, len(a.pages), shown, sc, imps, diff})
	} else {
		printIdentity(stdout, a.identity)
		printGrouped(stdout, len(a.pages), shown)
		printScore(stdout, sc, imps)
		if diff != nil {
			printBaseline(stdout, *diff)
		}
	}
	for _, f := range a.findings {
		if f.Level == "FAIL" {
			return 1
		}
	}
	if sc.Overall < opts.minScore {
		return 1
	}
	return 0
}

// loadBaseline reads a previous -json output and refuses one scored by
// another model version: scores are comparable only within one version.
func loadBaseline(path string) (*baseline, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("baseline: %w", err)
	}
	var b baseline
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("baseline %s is not -json output: %w", path, err)
	}
	if b.Score.ModelVersion != scoreModelVersion {
		return nil, fmt.Errorf("baseline %s uses score model %s, this run uses model %s: compare only within one model version (re-run the baseline audit with this version)",
			path, b.Score.ModelVersion, scoreModelVersion)
	}
	return &b, nil
}

// printIdentity writes the requested and final URL of a URL audit; nil writes nothing.
func printIdentity(w io.Writer, id *identity) {
	if id == nil {
		return
	}
	codes := make([]string, len(id.Hops))
	for i, h := range id.Hops {
		codes[i] = strconv.Itoa(h.Status)
	}
	plural := "s"
	if len(id.Hops) == 1 {
		plural = ""
	}
	canonical := id.CanonicalHost
	if canonical == "" {
		canonical = "none"
	}
	fmt.Fprintf(w, "Requested %s, final %s after %d redirect%s (%s); canonical host %s\n",
		id.Requested, id.Final, len(id.Hops), plural, strings.Join(codes, ", "), canonical)
}

// printGrouped merges findings that differ only by page, then lists them per
// section, FAIL first, by check id.
func printGrouped(w io.Writer, pages int, findings []finding) {
	type key struct{ section, check, level, message, fix string }
	var order []key
	where := map[key][]string{}
	for _, f := range findings {
		k := key{f.Section, f.Check, f.Level, f.Message, f.Fix}
		if _, seen := where[k]; !seen {
			order = append(order, k)
		}
		where[k] = append(where[k], f.Where)
	}
	fmt.Fprintf(w, "%d page(s) audited, %d distinct finding(s)\n", pages, len(order))
	for _, section := range sections {
		var items []key
		for _, k := range order {
			if k.section == section {
				items = append(items, k)
			}
		}
		sort.SliceStable(items, func(i, j int) bool {
			if rank[items[i].level] != rank[items[j].level] {
				return rank[items[i].level] > rank[items[j].level]
			}
			return items[i].check < items[j].check
		})
		if len(items) > 0 {
			fmt.Fprintf(w, "\n## %s\n", section)
		}
		for _, k := range items {
			at := where[k][0]
			if n := len(where[k]); n > 1 {
				at = fmt.Sprintf("%d pages, e.g. %s", n, at)
			}
			fmt.Fprintf(w, "%-4s %-22s %s\n     fix: %s  [%s]\n", k.level, k.check, k.message, k.fix, at)
		}
	}
}
