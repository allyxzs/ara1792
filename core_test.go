package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoRanked(t *testing.T) {
	s, err := Summarize(DemoItems())
	if err != nil || s.Count != 4 || s.Best != s.Items[0].Name { t.Fatal(s, err) }
	if s.Items[0].Score < s.Items[s.Count-1].Score { t.Fatal("not ranked") }
}
func TestScoreBounds(t *testing.T) {
	if Score(make([]float64, len(Fields))) < 0 { t.Fatal("low") }
	big := make([]float64, len(Fields))
	for i := range big { big[i] = 9999 }
	if Score(big) > 100 { t.Fatal("high") }
}
func TestEmptyRejected(t *testing.T) { if _, err := Summarize(nil); err == nil { t.Fatal("empty") } }
func TestNegativeRejected(t *testing.T) {
	vals := make([]float64, len(Fields)); vals[0] = -1
	if _, err := Summarize([]Item{{"x", vals}}); err == nil { t.Fatal("negative") }
}
func TestParseExample(t *testing.T) {
	data, _ := os.ReadFile("exemplo/exemplo.json")
	items, err := ParseItems(data)
	if err != nil || len(items) != 4 { t.Fatal(items, err) }
}
func TestParseGarbage(t *testing.T) { if _, err := ParseItems([]byte("hello")); err == nil { t.Fatal("garbage") } }
func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), Accent) { t.Fatal("chart") }
}
func TestVerdictsTrilingual(t *testing.T) {
	for _, sc := range []float64{90, 55, 10} {
		if Verdict(sc, "en") == Verdict(sc, "pt") || Verdict(sc, "en") == Verdict(sc, "es") { t.Fatal(sc) }
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, lg := range []string{`"en": {`, `"pt": {`, `"es": {`} {
		if !strings.Contains(Page, lg) { t.Fatal(lg) }
	}
	if !strings.Contains(Page, "localStorage") || !strings.Contains(Page, "data-lang") { t.Fatal("selector") }
	if strings.Count(Page, "\"sub\":") < 3 { t.Fatalf("key sub") }
	if strings.Count(Page, "\"demo\":") < 3 { t.Fatalf("key demo") }
	if strings.Count(Page, "\"run\":") < 3 { t.Fatalf("key run") }
	if strings.Count(Page, "\"input\":") < 3 { t.Fatalf("key input") }
	if strings.Count(Page, "\"results\":") < 3 { t.Fatalf("key results") }
	if strings.Count(Page, "\"score\":") < 3 { t.Fatalf("key score") }
	if strings.Count(Page, "\"average\":") < 3 { t.Fatalf("key average") }
	if strings.Count(Page, "\"best\":") < 3 { t.Fatalf("key best") }
	if strings.Count(Page, "\"items\":") < 3 { t.Fatalf("key items") }
	if strings.Count(Page, "\"empty\":") < 3 { t.Fatalf("key empty") }
	if strings.Count(Page, "\"footer\":") < 3 { t.Fatalf("key footer") }
	if strings.Count(Page, "\"hero\":") < 3 { t.Fatalf("key hero") }
	if strings.Count(Page, "\"title\":") < 3 { t.Fatalf("key title") }
	if strings.Count(Page, "\"slogan\":") < 3 { t.Fatalf("key slogan") }
}
func TestReadmes(t *testing.T) {
	en, _ := os.ReadFile("README.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") { t.Fatal("links") }
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.md") { t.Fatal(f) }
	}
}
