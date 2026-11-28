package main

import (
	"fmt"
	"io"
	"math"
	"sort"
)

// scoreModelVersion stamps the scoring rules; compare scores only within one version.
const scoreModelVersion = "2"

// capScore is the highest Overall a site with a critical finding can reach.
const capScore = 59

const (
	crawlIndex  = "Crawl and Index"
	onPageCat   = "On-Page"
	linksArch   = "Links and Architecture"
	perfCat     = "Performance"
	rendering   = "Rendering (no-JS)"
	security    = "Security"
	structuredC = "Structured data, social and GEO"
)

// categories lists the score categories in output order with their weight in Overall.
var categories = []struct {
	name   string
	weight float64
}{
	{crawlIndex, 25}, {onPageCat, 15}, {linksArch, 15}, {perfCat, 15},
	{rendering, 10}, {security, 10}, {structuredC, 10},
}

// target says which audits can produce a check.
type target int

const (
	anyTarget target = iota
	remoteOnly
	localOnly
)

// scoredCheck places a check in a category; effort is the fix cost: 1 config
// or markup, 2 template or build, 3 architecture or content.
type scoredCheck struct {
	category string
	effort   int
	target   target
}

// scoredChecks holds every check that can lower the score: the checks with a
// WARN or FAIL level, plus noindex, which only feeds a cap. INFO-only checks
// are absent.
var scoredChecks = map[string]scoredCheck{
	"robots-txt":           {crawlIndex, 1, anyTarget},
	"sitemap":              {crawlIndex, 2, anyTarget},
	"canonical":            {crawlIndex, 1, anyTarget},
	"hreflang":             {crawlIndex, 2, anyTarget},
	"hreflang-consistency": {crawlIndex, 2, anyTarget},
	"noindex":              {crawlIndex, 1, anyTarget},
	"doctype":              {crawlIndex, 1, anyTarget},
	"charset":              {crawlIndex, 1, anyTarget},
	"soft-404":             {crawlIndex, 2, remoteOnly},
	"redirect-chain":       {crawlIndex, 1, remoteOnly},
	"host-canonical":       {crawlIndex, 1, remoteOnly},

	"title":                      {onPageCat, 1, anyTarget},
	"title-length":               {onPageCat, 1, anyTarget},
	"meta-description":           {onPageCat, 1, anyTarget},
	"meta-description-length":    {onPageCat, 1, anyTarget},
	"duplicate-title":            {onPageCat, 2, anyTarget},
	"duplicate-meta-description": {onPageCat, 2, anyTarget},
	"h1":                         {onPageCat, 1, anyTarget},
	"headings":                   {onPageCat, 2, anyTarget},
	"heading-order":              {onPageCat, 1, anyTarget},
	"img-alt":                    {onPageCat, 1, anyTarget},
	"lang":                       {onPageCat, 1, anyTarget},
	"content-amount":             {onPageCat, 3, anyTarget},
	"viewport":                   {onPageCat, 1, anyTarget},
	"font-size":                  {onPageCat, 1, anyTarget},
	"legible-fonts":              {onPageCat, 1, anyTarget},
	"favicon":                    {onPageCat, 1, anyTarget},
	"email-privacy":              {onPageCat, 2, anyTarget},

	"broken-links":    {linksArch, 1, localOnly},
	"anchor-text":     {linksArch, 1, anyTarget},
	"crawlable-links": {linksArch, 2, anyTarget},
	"internal-links":  {linksArch, 2, anyTarget},
	"nofollow":        {linksArch, 1, anyTarget},

	"html-size":           {perfCat, 2, anyTarget},
	"render-blocking-js":  {perfCat, 1, anyTarget},
	"render-blocking-css": {perfCat, 2, anyTarget},
	"font-display":        {perfCat, 1, anyTarget},
	"requests":            {perfCat, 2, anyTarget},
	"img-dimensions":      {perfCat, 1, anyTarget},
	"inline-styles":       {perfCat, 2, anyTarget},
	"deprecated-html":     {perfCat, 2, anyTarget},
	"minify":              {perfCat, 2, anyTarget},
	"compression":         {perfCat, 1, remoteOnly},
	"cache":               {perfCat, 1, remoteOnly},

	"htmx-href":         {rendering, 2, anyTarget},
	"htmx-lazy-content": {rendering, 3, anyTarget},
	"flash":             {rendering, 3, anyTarget},
	"htmx-vary":         {rendering, 1, remoteOnly},

	"ssl":            {security, 2, remoteOnly},
	"https-redirect": {security, 1, remoteOnly},

	"structured-data": {structuredC, 2, anyTarget},
	"open-graph":      {structuredC, 1, anyTarget},
	"og-consistency":  {structuredC, 1, anyTarget},
	"og-description":  {structuredC, 1, anyTarget},
	"og-image":        {structuredC, 1, anyTarget},
	"og-locale":       {structuredC, 1, anyTarget},
	"twitter-card":    {structuredC, 1, anyTarget},
	"pubdate":         {structuredC, 2, anyTarget},
	"article-schema":  {structuredC, 2, anyTarget},
}

var scoredCheckIDs = func() []string {
	ids := make([]string, 0, len(scoredChecks))
	for id := range scoredChecks {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}()

var severity = map[string]float64{"FAIL": 1, "WARN": 0.4}

// categoryScore is one category of the score; weight is its nominal weight in Overall.
type categoryScore struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Weight float64 `json:"weight"`
}

// coverage is the share of the discovered pages the audit read.
type coverage struct {
	Audited    int     `json:"audited"`
	Discovered int     `json:"discovered"`
	Ratio      float64 `json:"ratio"`
}

// score is the site score derived from the findings, rounded to one decimal.
// Grade is the displayed grade: low confidence (coverage under 30%) caps it
// at GradeCap while Overall stays uncapped, so trends remain comparable.
type score struct {
	ModelVersion string          `json:"model_version"`
	Overall      float64         `json:"overall"`
	Grade        string          `json:"grade"`
	GradeCap     string          `json:"grade_cap,omitempty"`
	Capped       bool            `json:"capped"`
	Coverage     coverage        `json:"coverage"`
	Confidence   string          `json:"confidence"`
	Categories   []categoryScore `json:"categories"`
}

// improvement is one (check, level) group of findings with the exact Overall
// points gained by clearing it.
type improvement struct {
	Check    string  `json:"check"`
	Level    string  `json:"level"`
	Affected int     `json:"affected"`
	Gain     float64 `json:"gain"`
	Effort   int     `json:"effort"`
	Fix      string  `json:"fix"`
}

// scoring computes the score of one audit as a pure function of its findings.
//
// A check is applicable when it is in scoredChecks and the audit kind (live
// URL or directory) can produce it, whether or not it fired; a category with
// no applicable check is left out and the remaining weights renormalized.
// The penalty of a check sums, over its FAIL (1.0) and WARN (0.4) findings,
// severity times ratio, capped at 1: the ratio is 1 for a site-level finding
// and (affected+1)/(pages+2) for page-level ones, so one bad page out of five
// costs 2/7 of the check, not all of it. INFO findings never score.
// Category score = 100*(1 - mean penalty of its applicable checks); Overall is
// the weighted mean of category scores, capped at capScore when the findings
// show ssl or https-redirect FAIL, robots.txt disallowing /, or noindex on home.
// Coverage is pages over discovered, the pages the audit could have read
// (taken as pages when lower).
type scoring struct {
	pages      int
	discovered int
	remote     bool
	home       string
}

type group struct{ check, level string }

func (s scoring) applies(c scoredCheck) bool {
	return c.target == anyTarget || (c.target == remoteOnly) == s.remote
}

func (s scoring) penalty(check string, where map[group]map[string]bool) float64 {
	p := 0.0
	for _, level := range []string{"FAIL", "WARN"} {
		pages := where[group{check, level}]
		if len(pages) == 0 {
			continue
		}
		ratio := 1.0
		if !pages["site"] {
			ratio = float64(len(pages)+1) / float64(s.pages+2)
		}
		p += severity[level] * ratio
	}
	return math.Min(p, 1)
}

func (s scoring) capped(fs []finding) bool {
	for _, f := range fs {
		switch {
		case f.Level == "FAIL" && (f.Check == "ssl" || f.Check == "https-redirect"),
			f.Check == "robots-txt" && f.Message == msgDisallowAll,
			f.Check == "noindex" && f.Where == s.home:
			return true
		}
	}
	return false
}

func (s scoring) overall(fs []finding) (float64, bool, []categoryScore) {
	where := map[group]map[string]bool{}
	for _, f := range fs {
		g := group{f.Check, f.Level}
		if where[g] == nil {
			where[g] = map[string]bool{}
		}
		where[g][f.Where] = true
	}
	var cats []categoryScore
	var sum, weights float64
	for _, c := range categories {
		n, penalty := 0, 0.0
		for _, id := range scoredCheckIDs {
			if spec := scoredChecks[id]; spec.category == c.name && s.applies(spec) {
				n++
				penalty += s.penalty(id, where)
			}
		}
		if n == 0 {
			continue
		}
		catScore := 100 * (1 - penalty/float64(n))
		cats = append(cats, categoryScore{c.name, catScore, c.weight})
		sum += c.weight * catScore
		weights += c.weight
	}
	total, capped := sum/weights, s.capped(fs)
	if capped {
		total = math.Min(total, capScore)
	}
	return total, capped, cats
}

func (s scoring) score(fs []finding) score {
	total, capped, cats := s.overall(fs)
	for i := range cats {
		cats[i].Score = round1(cats[i].Score)
	}
	total = round1(total)
	cov := s.coverage()
	conf, g, gradeCap := confidence(cov.Ratio), grade(total), ""
	if conf == "low" {
		gradeCap = "B"
		if g == "A" {
			g = gradeCap
		}
	}
	return score{scoreModelVersion, total, g, gradeCap, capped, cov, conf, cats}
}

func (s scoring) coverage() coverage {
	discovered := max(s.discovered, s.pages)
	ratio := 1.0
	if discovered > 0 {
		ratio = float64(s.pages) / float64(discovered)
	}
	return coverage{s.pages, discovered, math.Round(ratio*100) / 100}
}

func confidence(ratio float64) string {
	switch {
	case ratio < 0.3:
		return "low"
	case ratio < 0.7:
		return "medium"
	}
	return "high"
}

// improvements returns every finding group whose removal raises Overall,
// ranked by gain per effort point, then check id and level.
func (s scoring) improvements(fs []finding) []improvement {
	base, _, _ := s.overall(fs)
	var order []group
	first := map[group]finding{}
	affected := map[group]map[string]bool{}
	for _, f := range fs {
		g := group{f.Check, f.Level}
		if _, seen := first[g]; !seen {
			order = append(order, g)
			first[g] = f
			affected[g] = map[string]bool{}
		}
		affected[g][f.Where] = true
	}
	out := []improvement{}
	for _, g := range order {
		spec, ok := scoredChecks[g.check]
		if !ok {
			continue
		}
		var rest []finding
		for _, f := range fs {
			if f.Check != g.check || f.Level != g.level {
				rest = append(rest, f)
			}
		}
		cleared, _, _ := s.overall(rest)
		if gain := round1(cleared - base); gain > 0 {
			out = append(out, improvement{g.check, g.level, len(affected[g]), gain, spec.effort, first[g].Fix})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		ri, rj := out[i].Gain/float64(out[i].Effort), out[j].Gain/float64(out[j].Effort)
		if ri != rj {
			return ri > rj
		}
		if out[i].Check != out[j].Check {
			return out[i].Check < out[j].Check
		}
		return out[i].Level < out[j].Level
	})
	return out
}

// baseline is the part of a previous -json output a comparison reads.
type baseline struct {
	Findings []finding `json:"findings"`
	Score    score     `json:"score"`
}

// findingKey names a finding across runs: runs match on check and where;
// level is the level of its first finding, for display.
type findingKey struct {
	Check string `json:"check"`
	Level string `json:"level"`
	Where string `json:"where"`
}

type categoryDelta struct {
	Name  string  `json:"name"`
	Delta float64 `json:"delta"`
}

// baselineDiff compares a run with a baseline of the same score model:
// Previous is the baseline Overall, deltas are current minus baseline, and
// New and Resolved list the (check, where) pairs present on one side only.
type baselineDiff struct {
	ModelVersion string          `json:"model_version"`
	Previous     float64         `json:"previous"`
	OverallDelta float64         `json:"overall_delta"`
	Categories   []categoryDelta `json:"categories"`
	New          []findingKey    `json:"new"`
	Resolved     []findingKey    `json:"resolved"`
}

func compareBaseline(prev *baseline, sc score, fs []finding) baselineDiff {
	d := baselineDiff{sc.ModelVersion, prev.Score.Overall, round1(sc.Overall - prev.Score.Overall), []categoryDelta{},
		missingFrom(prev.Findings, fs), missingFrom(fs, prev.Findings)}
	before := map[string]float64{}
	for _, c := range prev.Score.Categories {
		before[c.Name] = c.Score
	}
	for _, c := range sc.Categories {
		if b, ok := before[c.Name]; ok {
			d.Categories = append(d.Categories, categoryDelta{c.Name, round1(c.Score - b)})
		}
	}
	return d
}

// missingFrom returns the (check, where) pairs of fs absent from other,
// sorted by check then where.
func missingFrom(other, fs []finding) []findingKey {
	type pair struct{ check, where string }
	seen := map[pair]bool{}
	for _, f := range other {
		seen[pair{f.Check, f.Where}] = true
	}
	out := []findingKey{}
	for _, f := range fs {
		if p := (pair{f.Check, f.Where}); !seen[p] {
			seen[p] = true
			out = append(out, findingKey{f.Check, f.Level, f.Where})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Check != out[j].Check {
			return out[i].Check < out[j].Check
		}
		return out[i].Where < out[j].Where
	})
	return out
}

// printBaseline writes the deltas and the new and resolved findings.
func printBaseline(w io.Writer, d baselineDiff) {
	fmt.Fprintf(w, "\n## Baseline (model %s)\nOverall %+.1f since the baseline (was %.1f)\n", d.ModelVersion, d.OverallDelta, d.Previous)
	for _, c := range d.Categories {
		fmt.Fprintf(w, "  %-32s %+5.1f\n", c.Name, c.Delta)
	}
	for _, part := range []struct {
		label string
		keys  []findingKey
	}{{"New", d.New}, {"Resolved", d.Resolved}} {
		fmt.Fprintf(w, "%s (%d)\n", part.label, len(part.keys))
		for _, k := range part.keys {
			fmt.Fprintf(w, "  %-4s %-22s %s\n", k.Level, k.Check, k.Where)
		}
	}
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

func grade(overall float64) string {
	switch {
	case overall >= 90:
		return "A"
	case overall >= 80:
		return "B"
	case overall >= 70:
		return "C"
	case overall >= 60:
		return "D"
	}
	return "F"
}

// printScore writes the score block and the top five improvements.
func printScore(w io.Writer, sc score, imps []improvement) {
	capped := ""
	if sc.Capped {
		capped = fmt.Sprintf(", capped at %d by a critical finding", capScore)
	}
	if sc.GradeCap != "" {
		capped += fmt.Sprintf(", page-level result (low coverage caps the grade at %s)", sc.GradeCap)
	}
	fmt.Fprintf(w, "\n## Score (model %s)\nOverall %.1f/100, grade %s%s\n", sc.ModelVersion, sc.Overall, sc.Grade, capped)
	fmt.Fprintf(w, "Pages audited: %d/%d, confidence %s\n", sc.Coverage.Audited, sc.Coverage.Discovered, sc.Confidence)
	for _, c := range sc.Categories {
		fmt.Fprintf(w, "  %-32s %5.1f  weight %g\n", c.Name, c.Score, c.Weight)
	}
	if len(imps) == 0 {
		return
	}
	fmt.Fprintln(w, "\n## Top improvements (gain per effort)")
	for _, im := range head(imps, 5) {
		fmt.Fprintf(w, "+%-5.1f %-4s %-22s effort %d, %d affected\n       fix: %s\n", im.Gain, im.Level, im.Check, im.Effort, im.Affected, im.Fix)
	}
}
