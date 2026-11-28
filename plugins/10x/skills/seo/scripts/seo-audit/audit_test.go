package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/site.golden from the current output")

func auditSite(t *testing.T) *audit {
	t.Helper()
	a := &audit{
		site: newSite("testdata/site", "https://test.example", nil),
		opts: options{target: "testdata/site", excludes: []string{"slides/*"}, minLevel: "INFO"},
	}
	if err := a.run(); err != nil {
		t.Fatal(err)
	}
	return a
}

func hasFinding(fs []finding, want finding) bool {
	for _, f := range fs {
		if f == want {
			return true
		}
	}
	return false
}

// TODO: uncomment and validate with user
func TestSectionChecks(t *testing.T) {
	a := auditSite(t)
	const home, about, post = "https://test.example/", "https://test.example/about/", "https://test.example/post/my_post/"
	tests := []struct {
		name string
		want finding
	}{
		{"title length", finding{onPage, "title-length", "WARN", "title is 5 chars: 'About'", "aim for 50-60 chars, keyword first, site name as suffix", about}},
		{"missing description", finding{onPage, "meta-description", "FAIL", "missing meta description", "120-160 chars summarising the page", about}},
		{"two h1", finding{onPage, "h1", "WARN", "2 <h1> on the page", "exactly one <h1> stating the page topic", about}},
		{"heading order", finding{onPage, "heading-order", "WARN", "h1 followed by h4 ('Articles récents')", "do not skip levels; restyle with CSS instead of picking a smaller tag", home}},
		{"relative canonical", finding{onPage, "canonical", "WARN", "canonical href is not absolute", "use an absolute https URL", about}},
		{"img alt", finding{onPage, "img-alt", "FAIL", "1 <img> without alt: ['/img/tomato.png']", "descriptive alt; alt=\"\" only for decorative images", post}},
		{"hreflang x-default", finding{onPage, "hreflang", "WARN", "hreflang set without x-default", "add an x-default alternate", home}},
		{"json-ld parse", finding{onPage, "structured-data", "FAIL", "JSON-LD does not parse", "emit JSON with jsonify, never by hand", post}},
		{"broken links", finding{links, "broken-links", "FAIL", "3 internal link(s) to missing files: ['/Missing_Page/', '/feed.xml', '/missing/']", "fix the link or the target slug", home}},
		{"javascript href", finding{links, "crawlable-links", "WARN", "<a> without real href ('Menu')", "every navigation link needs an href crawlers can follow", home}},
		{"empty anchor", finding{links, "anchor-text", "WARN", "1 link(s) with no accessible text: ['/feed.xml']", "add visible text or aria-label (icon links)", home}},
		{"weak anchor", finding{links, "anchor-text", "INFO", "generic anchor text: ['click here']", "describe the target in the link text", home}},
		{"htmx lazy", finding{links, "htmx-lazy-content", "WARN", "<div> loads content on 'revealed': crawlers will not see it", "render indexable content server side; lazy-load only secondary widgets", post}},
		{"htmx href", finding{links, "htmx-href", "FAIL", "<a hx-get='/more'> without href", "keep a real href to the full-page URL; hx-get or hx-boost enhances it", post}},
		{"zoom blocked", finding{usability, "viewport", "WARN", "viewport blocks zoom", "drop user-scalable=no and maximum-scale", about}},
		{"email", finding{usability, "email-privacy", "WARN", "plain email address in HTML: ['contact@example.org', 'jean.dupont@example.org']", "contact form, or assemble the address client side (cloaked mailto)", home}},
		{"iframe", finding{usability, "iframes", "INFO", "1 iframe(s)", "keep indexable content out of iframes", about}},
		{"small css font", finding{usability, "legible-fonts", "WARN", "/style.css: font-size below 12px: ['.meta,\\n.date 10px']", "min 12px for any text, 14px+ for metadata", "site"}},
		{"base css font", finding{usability, "font-size", "WARN", "/style.css: base font 14px", "base font >= 16px on mobile (override in project CSS)", "site"}},
		{"blocking script", finding{performance, "render-blocking-js", "WARN", "blocking scripts in <head>: ['/js/app.js']", "add defer (or async for independent scripts)", post}},
		{"deprecated tags", finding{performance, "deprecated-html", "WARN", "deprecated tags: {'center': 1, 'font': 2}", "replace with semantic HTML + CSS", post}},
		{"google fonts", finding{performance, "font-display", "WARN", "Google Fonts without display=swap: https://fonts.googleapis.com/css?family=Open+Sans", "append &display=swap or self-host with font-display: swap", home}},
		{"og image", finding{social, "og-image", "FAIL", "og:image is not absolute", "absolute https URL, 1200x630", home}},
		{"og locale", finding{social, "og-locale", "WARN", "og:locale 'fr' not in ll_CC form", "e.g. fr_FR, en_US", home}},
		{"article pubdate", finding{geo, "pubdate", "WARN", "article without machine-readable publication date", "datePublished in JSON-LD and article:published_time", post}},
		{"article schema", finding{geo, "article-schema", "WARN", "article page without Article/BlogPosting JSON-LD", "BlogPosting with headline, datePublished, dateModified, author, image", post}},
		{"analytics", finding{technology, "analytics", "INFO", "no analytics detected", "add privacy-friendly analytics if traffic matters", "site"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !hasFinding(a.findings, tt.want) {
				t.Errorf("missing %+v", tt.want)
			}
		})
	}
}

// TODO: uncomment and validate with user
func TestAggregatedFindings(t *testing.T) {
	a := auditSite(t)
	tests := []struct {
		name string
		want finding
	}{
		{"thin content", finding{onPage, "content-amount", "WARN", "3 page(s) under 500 words: ['/about/ (13)', '/ (26)', '/post/my_post/ (7)']", "500+ words on pages meant to rank; merge or noindex thin pages", "site"}},
		{"unfriendly urls", finding{links, "friendly-urls", "INFO", "2 URL(s) with underscores, capitals or > 115 chars: ['/Missing_Page/', '/post/my_post/']", "lowercase hyphenated slugs for new pages; renaming live URLs needs 301 redirects", "site"}},
		{"hreflang codes", finding{onPage, "hreflang-consistency", "WARN", "hreflang codes differ: pages ['en', 'fr'] vs sitemap ['en', 'fr-fr', 'x-default']", "emit the same language codes in <head> and sitemap", "site"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !hasFinding(a.findings, tt.want) {
				t.Errorf("missing %+v", tt.want)
			}
		})
	}
}

// TODO: uncomment and validate with user
func TestNoindexPagesSkipContentChecks(t *testing.T) {
	a := auditSite(t)
	skipped := map[string]bool{"https://test.example/hidden/": true, "https://test.example/page/2/": true, "https://test.example/404.html": true}
	contentChecks := map[string]bool{"title": true, "title-length": true, "meta-description": true, "h1": true, "canonical": true, "open-graph": true, "twitter-card": true}
	noindex := 0
	for _, f := range a.findings {
		if !skipped[f.Where] {
			continue
		}
		if f.Check == "noindex" {
			noindex++
		}
		if contentChecks[f.Check] {
			t.Errorf("content check ran on a skipped page: %+v", f)
		}
	}
	if noindex != len(skipped) {
		t.Errorf("got %d noindex findings, want %d", noindex, len(skipped))
	}
}

// TODO: uncomment and validate with user
func TestBoilerplate(t *testing.T) {
	pageWith := func(words ...string) *page { return &page{words: words} }
	five := []*page{pageWith("menu", "rare"), pageWith("menu"), pageWith("menu"), pageWith("other"), pageWith("x")}
	if got := boilerplate(five); !got["menu"] || got["rare"] || got["other"] {
		t.Errorf("got %v, want only menu", got)
	}
	if got := boilerplate(five[:4]); len(got) != 0 {
		t.Errorf("under 5 pages: got %v, want none", got)
	}
}

// TODO: uncomment and validate with user
func TestGroupedOutputGolden(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-base-url", "https://test.example", "-exclude", "slides/*", "testdata/site"}, &out, &errOut, nil)
	if code != 1 {
		t.Fatalf("exit %d, stderr %s", code, errOut.String())
	}
	golden := "testdata/site.golden"
	if *update {
		if err := os.WriteFile(golden, out.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if out.String() != string(want) {
		t.Errorf("output differs from %s:\n%s", golden, out.String())
	}
}

// TODO: uncomment and validate with user
func TestRunExitCodesAndFlags(t *testing.T) {
	empty := t.TempDir()
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{"no target", nil, 2, "", "expected exactly one target"},
		{"missing target", []string{"testdata/nope"}, 2, "", "does not exist"},
		{"bad min level", []string{"-min-level", "DEBUG", "testdata/clean"}, 2, "", "-min-level"},
		{"help", []string{"-h"}, 0, "", "usage:"},
		{"no html page", []string{empty}, 2, "", "no HTML page found"},
		{"clean site exits 0", []string{"testdata/clean", "-base-url", "https://clean.example"}, 0, "1 page(s) audited, 5 distinct finding(s)", ""},
		{"flags after target, double dash", []string{"testdata/site", "--base-url", "https://test.example", "--exclude", "slides/*", "--min-level", "FAIL"}, 1, "6 page(s) audited, 7 distinct finding(s)", ""},
		{"exclude repeatable", []string{"-exclude", "slides/*", "-exclude", "post/*", "-exclude", "about/*", "testdata/site"}, 1, "4 page(s) audited", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(tt.args, &out, &errOut, nil); code != tt.wantCode {
				t.Errorf("exit %d, want %d (stderr %s)", code, tt.wantCode, errOut.String())
			}
			if !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("stdout %q does not contain %q", out.String(), tt.wantOut)
			}
			if !strings.Contains(errOut.String(), tt.wantErr) {
				t.Errorf("stderr %q does not contain %q", errOut.String(), tt.wantErr)
			}
		})
	}
}

// TODO: uncomment and validate with user
func TestJSONOutput(t *testing.T) {
	var out bytes.Buffer
	run([]string{"-json", "-min-level", "WARN", "-exclude", "slides/*", "testdata/site"}, &out, &bytes.Buffer{}, nil)
	var got struct {
		Pages    int       `json:"pages"`
		Findings []finding `json:"findings"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Pages != 6 || len(got.Findings) == 0 {
		t.Fatalf("got %d pages, %d findings", got.Pages, len(got.Findings))
	}
	for _, f := range got.Findings {
		if f.Level == "INFO" {
			t.Errorf("INFO finding shown with -min-level WARN: %+v", f)
		}
	}
	if !strings.Contains(out.String(), `"message": "1 <img> without alt: ['/img/tomato.png']"`) {
		t.Error("JSON output must not HTML-escape messages")
	}
}

func remoteServer(t *testing.T, tls bool) *httptest.Server {
	t.Helper()
	page := func(body string) string {
		return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Remote fixture page title here</title>` +
			`<link rel="stylesheet" href="/style.css"></head><body>` + body + `</body></html>`
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Encoding", "gzip")
		gz := gzip.NewWriter(w)
		_, _ = gz.Write([]byte(page(`<h1>Home</h1><a href="/a#frag">A</a><a href="/gone">Gone</a><a href="https://elsewhere.example/">X</a>`)))
		_ = gz.Close()
	})
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(page(`<h1>A</h1><div hx-get="/x" hx-trigger="load">x</div><a href="/">Home</a>`)))
	})
	mux.HandleFunc("/gone", http.NotFound)
	mux.HandleFunc("/robots.txt", http.NotFound)
	mux.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=60")
		_, _ = w.Write([]byte("body{font-size:16px}"))
	})
	mux.HandleFunc("/this-page-should-not-exist-10x", func(w http.ResponseWriter, r *http.Request) {})
	srv := httptest.NewUnstartedServer(mux)
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	if tls {
		srv.StartTLS()
	} else {
		srv.Start()
	}
	t.Cleanup(srv.Close)
	return srv
}

// TODO: uncomment and validate with user
func TestRemoteCrawl(t *testing.T) {
	srv := remoteServer(t, false)
	a := &audit{site: newSite(srv.URL+"/", "", srv.Client()), opts: options{target: srv.URL + "/", maxPages: 5, minLevel: "INFO"}}
	if err := a.run(); err != nil {
		t.Fatal(err)
	}
	if len(a.pages) != 2 || a.pages[0].title != "Remote fixture page title here" || a.pages[1].url != srv.URL+"/a" {
		t.Fatalf("crawl: got %d pages", len(a.pages))
	}
	tests := []struct {
		name string
		want finding
	}{
		{"uncompressed html", finding{performance, "compression", "FAIL", "HTML served uncompressed: " + srv.URL + "/a answered content-encoding none to 3 GETs (Accept-Encoding gzip, gzip, then br, gzip)", "enable gzip/brotli on the server or CDN", srv.URL + "/a"}},
		{"short cache", finding{performance, "cache", "WARN", "/style.css: cache-control 'max-age=60'", "static assets: max-age=31536000, immutable when fingerprinted", "site"}},
		{"soft 404", finding{technology, "soft-404", "FAIL", "unknown URL returns 200", "return 404 status for missing pages", "site"}},
		{"no robots", finding{onPage, "robots-txt", "FAIL", "no robots.txt", "serve robots.txt with a Sitemap: line", "site"}},
		{"plain http", finding{technology, "ssl", "FAIL", "site is not served over HTTPS", "serve over HTTPS", "site"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !hasFinding(a.findings, tt.want) {
				t.Errorf("missing %+v", tt.want)
			}
		})
	}
	for _, f := range a.findings {
		if f.Check == "compression" && f.Where == srv.URL+"/" {
			t.Errorf("gzip page reported uncompressed: %+v", f)
		}
	}
}

// TODO: uncomment and validate with user
func TestRemoteTransport(t *testing.T) {
	srv := remoteServer(t, true)
	a := &audit{site: newSite(srv.URL+"/a", "", srv.Client()), opts: options{target: srv.URL + "/a", maxPages: 1, minLevel: "INFO"}}
	if err := a.run(); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		want finding
	}{
		{"http not redirected", finding{technology, "https-redirect", "FAIL", "http:// answers 400 ", "301 redirect all http traffic to https", "site"}},
		{"no hsts", finding{technology, "hsts", "INFO", "no Strict-Transport-Security header", "add HSTS (max-age=31536000)", "site"}},
		{"htmx vary", finding{technology, "htmx-vary", "WARN", "HTMX page without Vary: HX-Request", "send Vary: HX-Request so caches never serve a partial as a full page", "site"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !hasFinding(a.findings, tt.want) {
				t.Errorf("missing %+v", tt.want)
			}
		})
	}
}
func TestCompressionRetriesBeforeFail(t *testing.T) {
	tests := []struct {
		name     string
		encoding func(get int, accept string) string
		wantFail bool
	}{
		{"uncompressed once then gzip", func(get int, _ string) string {
			if get > 1 {
				return "gzip"
			}
			return ""
		}, false},
		{"brotli only", func(_ int, accept string) string {
			if strings.Contains(accept, "br") {
				return "br"
			}
			return ""
		}, false},
		{"never compressed", func(int, string) string { return "" }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gets := 0
			mux := http.NewServeMux()
			mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					return
				}
				gets++
				body := []byte(`<!doctype html><html lang="en"><head><title>Compression fixture</title></head><body><h1>Hi</h1></body></html>`)
				w.Header().Set("Content-Type", "text/html")
				switch tt.encoding(gets, r.Header.Get("Accept-Encoding")) {
				case "gzip":
					w.Header().Set("Content-Encoding", "gzip")
					gz := gzip.NewWriter(w)
					_, _ = gz.Write(body)
					_ = gz.Close()
				case "br":
					w.Header().Set("Content-Encoding", "br")
					_, _ = w.Write([]byte("not decoded"))
				default:
					_, _ = w.Write(body)
				}
			})
			srv := httptest.NewServer(mux)
			t.Cleanup(srv.Close)
			a := &audit{site: newSite(srv.URL+"/", "", srv.Client()), opts: options{target: srv.URL + "/", maxPages: 1, minLevel: "INFO"}}
			if err := a.run(); err != nil {
				t.Fatal(err)
			}
			var fails []finding
			for _, f := range a.findings {
				if f.Check == "compression" {
					fails = append(fails, f)
				}
			}
			if !tt.wantFail {
				if len(fails) != 0 {
					t.Errorf("compressing server reported: %+v", fails)
				}
				return
			}
			want := "HTML served uncompressed: " + srv.URL + "/ answered content-encoding none to 3 GETs (Accept-Encoding gzip, gzip, then br, gzip)"
			if len(fails) != 1 || fails[0].Level != "FAIL" || fails[0].Message != want {
				t.Errorf("got %+v, want one FAIL %q", fails, want)
			}
			if gets != 3 {
				t.Errorf("%d GETs, want 3", gets)
			}
		})
	}
}

// httpsRedirect answers every plain http request with a 301 to https, so a
// TLS fixture passes the https-redirect check.
type httpsRedirect struct{ next http.RoundTripper }

func (h httpsRedirect) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Scheme != "http" {
		return h.next.RoundTrip(r)
	}
	to := *r.URL
	to.Scheme = "https"
	return &http.Response{StatusCode: http.StatusMovedPermanently, Header: http.Header{"Location": {to.String()}},
		Body: http.NoBody, Request: r}, nil
}

// goodPage renders a page that passes every page-level check.
func goodPage(url string, n int) string {
	title := fmt.Sprintf("Fixture page %02d about a distinct and useful topic", n)
	desc := fmt.Sprintf("Fixture page %02d explains one topic in enough detail to be worth a visit from search.", n)
	return `<!doctype html><html lang="en"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width,initial-scale=1">` +
		"<title>" + title + `</title><meta name="description" content="` + desc + `">` +
		`<link rel="canonical" href="` + url + `"><link rel="icon" href="/favicon.svg">` +
		`<meta property="og:title" content="` + title + `"><meta property="og:description" content="` + desc + `">` +
		`<meta property="og:image" content="https://cdn.example/og.png"><meta property="og:url" content="` + url + `">` +
		`<meta property="og:type" content="website"><meta name="twitter:card" content="summary_large_image">` +
		`<script type="application/ld+json">{"@context":"https://schema.org","@type":"WebSite","name":"Fixture"}</script>` +
		"</head><body><h1>" + title + "</h1><h2>Details</h2><p>" + strings.Repeat("content ", 520) + `</p><a href="/">Home</a> <a href="/p01/">First page</a></body></html>`
}

// sitemapServer serves a TLS site of 18 good pages listed through a sitemap
// index; its client follows plain http to https with a 301.
func sitemapServer(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.StartTLS()
	t.Cleanup(srv.Close)
	paths := []string{"/"}
	for i := 1; i <= 17; i++ {
		paths = append(paths, fmt.Sprintf("/p%02d/", i))
	}
	urlset := func(ps ...string) string {
		var b strings.Builder
		b.WriteString(`<?xml version="1.0"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
		for _, p := range ps {
			b.WriteString("<url><loc>" + p + "</loc></url>")
		}
		return b.String() + "</urlset>"
	}
	var abs []string
	for i := len(paths) - 1; i >= 0; i-- {
		abs = append(abs, srv.URL+paths[i])
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "User-agent: *\nAllow: /\nSitemap: %s/sitemap_index.xml\n", srv.URL)
	})
	mux.HandleFunc("/sitemap_index.xml", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `<?xml version="1.0"?><sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`+
			`<sitemap><loc>%[1]s/a.xml</loc></sitemap><sitemap><loc>%[1]s/b.xml</loc></sitemap></sitemapindex>`, srv.URL)
	})
	mux.HandleFunc("/a.xml", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, urlset(append(abs[:9:9], "https://other.example/off-host/")...))
	})
	mux.HandleFunc("/b.xml", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, urlset(append(abs[9:], abs[3]+"#dup")...))
	})
	mux.HandleFunc("/llms.txt", func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "# Fixture") })
	for i, p := range paths {
		mux.HandleFunc(p+"{$}", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
			w.Header().Set("Content-Encoding", "gzip")
			gz := gzip.NewWriter(w)
			_, _ = gz.Write([]byte(goodPage(srv.URL+p, i)))
			_ = gz.Close()
		})
	}
	srv.Config.Handler = mux
	client := srv.Client()
	client.Transport = httpsRedirect{client.Transport}
	return srv, client
}

func TestSitemapSampleCoverage(t *testing.T) {
	srv, client := sitemapServer(t)
	type output struct {
		Pages int   `json:"pages"`
		Score score `json:"score"`
	}
	tests := []struct {
		name       string
		args       []string
		audited    int
		confidence string
		grade      string
		gradeCap   string
		notice     string
	}{
		{"default audits the whole sitemap", nil, 18, "high", "A", "", "Auditing 18 of 18 sitemap URLs (use -max-pages 1 for the home page only)"},
		{"small sample caps the grade", []string{"-max-pages", "5"}, 5, "low", "B", "B", "Auditing 5 of 18 sitemap URLs"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(append(append([]string{"-json"}, tt.args...), srv.URL+"/"), &out, &errOut, client)
			var got output
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatalf("exit %d, stderr %s: %v", code, errOut.String(), err)
			}
			sc := got.Score
			if got.Pages != tt.audited || sc.Coverage.Audited != tt.audited || sc.Coverage.Discovered != 18 ||
				math.Abs(sc.Coverage.Ratio-float64(tt.audited)/18) > 0.01 {
				t.Errorf("pages %d, coverage %+v, want %d/18", got.Pages, sc.Coverage, tt.audited)
			}
			if sc.ModelVersion != "2" || sc.Confidence != tt.confidence || sc.Grade != tt.grade || sc.GradeCap != tt.gradeCap || sc.Overall < 90 {
				t.Errorf("score %+v, want confidence %s, grade %s, cap %q, uncapped overall >= 90", sc, tt.confidence, tt.grade, tt.gradeCap)
			}
			if !strings.Contains(errOut.String(), tt.notice) {
				t.Errorf("stderr %q does not contain %q", errOut.String(), tt.notice)
			}
		})
	}
	var out bytes.Buffer
	run([]string{"-max-pages", "5", srv.URL + "/"}, &out, &bytes.Buffer{}, client)
	for _, want := range []string{"Pages audited: 5/18, confidence low", "page-level result"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("text output lacks %q:\n%s", want, out.String())
		}
	}
	a := &audit{site: newSite(srv.URL, "", client), opts: options{target: srv.URL, maxPages: 3, minLevel: "INFO"}}
	if err := a.run(); err != nil {
		t.Fatal(err)
	}
	var urls []string
	for _, p := range a.pages {
		urls = append(urls, p.url)
	}
	if want := []string{srv.URL + "/", srv.URL + "/p01/", srv.URL + "/p02/"}; !reflect.DeepEqual(urls, want) {
		t.Errorf("sample %q, want home first then sorted %q", urls, want)
	}
}

// hostServer routes every host name to one local server, so a test can use
// apex and www names; handler sees the requested name in r.Host.
func hostServer(t *testing.T, handler http.HandlerFunc) *http.Client {
	t.Helper()
	srv := httptest.NewUnstartedServer(handler)
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.Start()
	t.Cleanup(srv.Close)
	dial := func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
	}
	return &http.Client{Transport: &http.Transport{DialContext: dial}}
}

func redirectFixturePage(canonical string) string {
	return `<!doctype html><html lang="en"><head><title>Redirect fixture page</title>` +
		`<link rel="canonical" href="` + canonical + `"></head><body><h1>Hi</h1></body></html>`
}

// redirectAudit audits target on a server that redirects each path in chain
// to the next with status, and serves a page with canonical everywhere else.
func redirectAudit(t *testing.T, target string, status int, chain map[string]string, canonical string) *audit {
	t.Helper()
	client := hostServer(t, func(w http.ResponseWriter, r *http.Request) {
		if to, ok := chain[r.Host+r.URL.Path]; ok {
			http.Redirect(w, r, to, status)
			return
		}
		if r.URL.Path != "/" && r.URL.Path != "/c" && r.URL.Path != "/e" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, redirectFixturePage(canonical))
	})
	a := &audit{site: newSite(target, "", client), opts: options{target: target, maxPages: 1, minLevel: "INFO"}}
	if err := a.run(); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestRedirectChainAndHost(t *testing.T) {
	const apex, www = "http://example.test", "http://www.example.test"
	tests := []struct {
		name      string
		target    string
		status    int
		chain     map[string]string
		canonical string
		final     string
		hops      int
		want      []finding
	}{
		{"two hops warn", apex + "/a", 301, map[string]string{"example.test/a": "/b", "example.test/b": "/c"}, apex + "/c", apex + "/c", 2,
			[]finding{{onPage, "redirect-chain", "WARN", "2 redirects before the page: http://example.test/a 301, http://example.test/b 301", "link and redirect straight to the final URL", apex + "/c"}}},
		{"four hops fail", apex + "/a", 301, map[string]string{"example.test/a": "/b", "example.test/b": "/c2", "example.test/c2": "/d", "example.test/d": "/e"}, apex + "/e", apex + "/e", 4,
			[]finding{{onPage, "redirect-chain", "FAIL", "4 redirects before the page: http://example.test/a 301, http://example.test/b 301, http://example.test/c2 301, http://example.test/d 301", "link and redirect straight to the final URL", apex + "/e"}}},
		{"permanent host redirect", apex + "/", 308, map[string]string{"example.test/": www + "/"}, www + "/", www + "/", 1, nil},
		{"temporary host redirect", apex + "/", 302, map[string]string{"example.test/": www + "/"}, www + "/", www + "/", 1,
			[]finding{{onPage, "host-canonical", "WARN", "example.test reaches www.example.test through a 302, not a permanent 301/308", "redirect every host variant with a 301 or 308 to the canonical host", www + "/"}}},
		{"canonical on another host", www + "/", 0, nil, apex + "/", www + "/", 0,
			[]finding{{onPage, "host-canonical", "WARN", "final host www.example.test differs from canonical host example.test", "redirect every host variant with a 301 or 308 to the canonical host", www + "/"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := redirectAudit(t, tt.target, tt.status, tt.chain, tt.canonical)
			id := a.identity
			if id == nil || id.Requested != tt.target || id.Final != tt.final || len(id.Hops) != tt.hops {
				t.Fatalf("identity %+v, want %s -> %s in %d hops", id, tt.target, tt.final, tt.hops)
			}
			if a.pages[0].url != tt.final {
				t.Errorf("audited %s, want the final URL %s", a.pages[0].url, tt.final)
			}
			var got []finding
			for _, f := range a.findings {
				if f.Check == "redirect-chain" || f.Check == "host-canonical" {
					got = append(got, f)
					if _, ok := scoredChecks[f.Check]; !ok {
						t.Errorf("%s has no scoredChecks entry", f.Check)
					}
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v\nwant %+v", got, tt.want)
			}
		})
	}
	var out bytes.Buffer
	client := hostServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Host == "example.test" {
			http.Redirect(w, r, www+"/", http.StatusPermanentRedirect)
			return
		}
		_, _ = io.WriteString(w, redirectFixturePage(www+"/"))
	})
	run([]string{"-max-pages", "1", apex + "/"}, &out, &bytes.Buffer{}, client)
	if want := "Requested http://example.test/, final http://www.example.test/ after 1 redirect (308); canonical host www.example.test\n"; !strings.HasPrefix(out.String(), want) {
		t.Errorf("output starts %q, want %q", head(strings.SplitAfter(out.String(), "\n"), 1), want)
	}
}

func TestRedirectCountIgnoresSchemeUpgrade(t *testing.T) {
	tests := []struct {
		name string
		hops []hop
		want int
	}{
		{"none", nil, 0},
		{"scheme upgrade only", []hop{{"http://a.example/", "https://a.example/", 301}}, 0},
		{"upgrade then www", []hop{{"http://a.example/", "https://a.example/", 308}, {"https://a.example/", "https://www.a.example/", 308}}, 1},
		{"host change first", []hop{{"http://a.example/", "https://www.a.example/", 301}}, 1},
		{"upgrade later is counted", []hop{{"https://a.example/x", "http://a.example/y", 301}, {"http://a.example/y", "https://a.example/y", 301}}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := redirectCount(tt.hops); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
