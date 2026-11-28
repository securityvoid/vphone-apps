package repo

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// i18nLangs is the language table (REQ-I18N-001); English is the source.
var i18nLangs = []struct{ code, name string }{
	{"en", "English"},
	{"zh", "简体中文"},
	{"zh-TW", "繁體中文"},
	{"ja", "日本語"},
	{"ko", "한국어"},
	{"ru", "Русский"},
	{"es", "Español"},
	{"pt-BR", "Português (Brasil)"},
	{"de", "Deutsch"},
	{"fr", "Français"},
	{"tr", "Türkçe"},
}

const i18nIndexSentence = "English is the source. A change to README.md needs the same change in every translation."

const i18nFix = "apply the README.md change to this file"

// i18nPath is the repo-relative path of a language's README.
func i18nPath(code string) string {
	if code == "en" {
		return "README.md"
	}
	return filepath.ToSlash(filepath.Join("Documents", code, "README.md"))
}

// i18nSwitcher builds the expected first line of the README of language cur.
func i18nSwitcher(cur string) string {
	var parts []string
	for _, l := range i18nLangs {
		if l.code == cur {
			parts = append(parts, "<strong>"+l.name+"</strong>")
			continue
		}
		var href string
		switch {
		case cur == "en":
			href = i18nPath(l.code)
		case l.code == "en":
			href = "../../README.md"
		default:
			href = "../" + l.code + "/README.md"
		}
		parts = append(parts, `<a href="`+href+`">`+l.name+"</a>")
	}
	return `<div align="right">` + strings.Join(parts, " · ") + "</div>"
}

func i18nRead(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Errorf("%s: missing or unreadable (%v); %s", rel, err, i18nFix)
		return ""
	}
	return string(b)
}

var (
	i18nURL  = regexp.MustCompile("https?://[^\\s)>\"'`<]+")
	i18nLink = regexp.MustCompile(`\]\(([^)\s]+)\)|href="([^"]+)"`)
)

// i18nStructure returns the heading count (outside fences), the fenced code
// blocks and the sorted unique http(s) URLs of a Markdown text.
func i18nStructure(text string) (int, []string, []string) {
	var blocks []string
	var cur []string
	headings, in := 0, false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "```") {
			if in {
				blocks = append(blocks, strings.Join(cur, "\n"))
				cur = nil
			}
			in = !in
			continue
		}
		if in {
			cur = append(cur, line)
		} else if strings.HasPrefix(line, "#") {
			headings++
		}
	}
	seen := map[string]bool{}
	for _, u := range i18nURL.FindAllString(text, -1) {
		seen[u] = true
	}
	urls := make([]string, 0, len(seen))
	for u := range seen {
		urls = append(urls, u)
	}
	sort.Strings(urls)
	return headings, blocks, urls
}

// TestI18NLayout checks files, index, switchers and relative links
// (REQ-I18N-001, REQ-I18N-002).
func TestI18NLayout(t *testing.T) {
	index := i18nRead(t, "Documents/README.md")
	if !strings.Contains(index, i18nIndexSentence) {
		t.Errorf("Documents/README.md: index sentence missing: want %q; add it", i18nIndexSentence)
	}
	if strings.Contains(strings.SplitN(index, "\n", 2)[0], "<div align") {
		t.Errorf("Documents/README.md: the index must not carry a switcher")
	}
	for _, l := range i18nLangs {
		rel := i18nPath(l.code)
		if l.code != "en" && !strings.Contains(index, l.code+"/README.md") {
			t.Errorf("Documents/README.md: no link to %s; add a row for %s", rel, l.name)
		}
		text := i18nRead(t, rel)
		if text == "" {
			continue
		}
		if got, want := strings.SplitN(text, "\n", 2)[0], i18nSwitcher(l.code); got != want {
			t.Errorf("%s: switcher differs\nexpected: %s\nactual:   %s\n%s", rel, want, got, i18nFix)
		}
		i18nCheckLinks(t, rel, text)
	}
	i18nCheckLinks(t, "Documents/README.md", index)
	if !strings.Contains(index, "](../README.md)") {
		t.Errorf("Documents/README.md: no link to the English README.md; add the English row")
	}
}

// i18nRelLinks returns the repo-root-relative targets of the relative links
// in a file at rel (the switcher line is skipped; it is checked separately).
func i18nRelLinks(rel, text string) []string {
	if i := strings.Index(text, "\n"); i >= 0 && strings.HasPrefix(text, "<div align") {
		text = text[i:]
	}
	var out []string
	for _, m := range i18nLink.FindAllStringSubmatch(text, -1) {
		target := m[1] + m[2]
		if strings.HasPrefix(target, "http") || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		out = append(out, path.Join(path.Dir(rel), strings.SplitN(target, "#", 2)[0]))
	}
	sort.Strings(out)
	return out
}

// i18nCheckLinks fails for each relative link that does not resolve to a file.
func i18nCheckLinks(t *testing.T, rel, text string) {
	t.Helper()
	for _, p := range i18nRelLinks(rel, text) {
		if _, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(p))); err != nil {
			t.Errorf("%s: relative link to %q does not resolve; fix the path", rel, p)
		}
	}
}

// TestI18NFidelity compares every translation's structure with README.md
// (REQ-I18N-003).
func TestI18NFidelity(t *testing.T) {
	src := i18nRead(t, "README.md")
	wh, wb, wu := i18nStructure(src)
	for _, l := range i18nLangs[1:] {
		rel := i18nPath(l.code)
		text := i18nRead(t, rel)
		if text == "" {
			continue
		}
		gh, gb, gu := i18nStructure(text)
		if gh != wh {
			t.Errorf("%s: heading count: expected %d, actual %d; %s", rel, wh, gh, i18nFix)
		}
		if len(gb) != len(wb) {
			t.Errorf("%s: code block count: expected %d, actual %d; %s", rel, len(wb), len(gb), i18nFix)
		}
		for i := 0; i < len(wb) && i < len(gb); i++ {
			if gb[i] != wb[i] {
				t.Errorf("%s: code block %d differs\nexpected:\n%s\nactual:\n%s\n%s", rel, i, wb[i], gb[i], i18nFix)
			}
		}
		if got, want := i18nRelLinks(rel, text), i18nRelLinks("README.md", src); strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s: relative link targets differ\nexpected: %v\nactual:   %v\n%s", rel, want, got, i18nFix)
		}
		if strings.Join(gu, "\n") != strings.Join(wu, "\n") {
			t.Errorf("%s: URL set differs\nexpected: %v\nactual:   %v\n%s", rel, wu, gu, i18nFix)
		}
	}
}
