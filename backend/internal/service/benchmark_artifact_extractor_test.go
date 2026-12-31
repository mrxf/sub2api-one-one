package service

import (
	"strings"
	"testing"
)

func TestExtractBenchmarkArtifact(t *testing.T) {
	t.Run("extracts fenced svg and wraps in html", func(t *testing.T) {
		raw := "Here is your pelican:\n```svg\n<svg viewBox=\"0 0 100 100\"><circle cx=\"50\" cy=\"50\" r=\"40\"/></svg>\n```\nEnjoy!"
		htmlDoc, kind, size := ExtractBenchmarkArtifact(raw, BenchmarkOutputTypeAuto)
		if kind != BenchmarkArtifactSVG {
			t.Fatalf("expected kind=%s, got %s", BenchmarkArtifactSVG, kind)
		}
		if size != len(`<svg viewBox="0 0 100 100"><circle cx="50" cy="50" r="40"/></svg>`) {
			t.Fatalf("unexpected svg size: %d", size)
		}
		if !strings.Contains(htmlDoc, "<svg viewBox=") || !strings.Contains(htmlDoc, "<!DOCTYPE html>") {
			t.Fatalf("expected wrapped svg html, got: %s", htmlDoc)
		}
	})

	t.Run("extracts fenced html directly", func(t *testing.T) {
		raw := "```html\n<!DOCTYPE html><html><body><h1>Pelican</h1></body></html>\n```"
		htmlDoc, kind, size := ExtractBenchmarkArtifact(raw, BenchmarkOutputTypeAuto)
		if kind != BenchmarkArtifactHTML {
			t.Fatalf("expected kind=%s, got %s", BenchmarkArtifactHTML, kind)
		}
		if size == 0 || htmlDoc != "<!DOCTYPE html><html><body><h1>Pelican</h1></body></html>" {
			t.Fatalf("unexpected htmlDoc=%q size=%d", htmlDoc, size)
		}
	})

	t.Run("extracts raw svg without markdown fences", func(t *testing.T) {
		raw := `Sure! <svg width="200" height="200"><rect width="200" height="200"/></svg>`
		htmlDoc, kind, _ := ExtractBenchmarkArtifact(raw, BenchmarkOutputTypeAuto)
		if kind != BenchmarkArtifactSVG {
			t.Fatalf("expected kind=%s, got %s", BenchmarkArtifactSVG, kind)
		}
		if !strings.Contains(htmlDoc, `<rect width="200" height="200"/>`) {
			t.Fatalf("missing svg body in %s", htmlDoc)
		}
	})

	t.Run("escapes plain text fallback", func(t *testing.T) {
		raw := "Model refused to draw <script>alert(1)</script>"
		htmlDoc, kind, _ := ExtractBenchmarkArtifact(raw, BenchmarkOutputTypeAuto)
		if kind != BenchmarkArtifactText {
			t.Fatalf("expected kind=%s, got %s", BenchmarkArtifactText, kind)
		}
		if strings.Contains(htmlDoc, "<script>") {
			t.Fatalf("expected script tag to be escaped in plain text fallback: %s", htmlDoc)
		}
	})
}
