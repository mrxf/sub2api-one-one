package service

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

var (
	reFencedCodeBlock = regexp.MustCompile("(?s)```([a-zA-Z0-9_-]*)\\s*\\r?\\n(.*?)\\r?\\n```")
	reHTMLDocument    = regexp.MustCompile(`(?is)(<!DOCTYPE\s+html[^>]*>.*?</html>|<html[^>]*>.*?</html>)`)
	reSVGDocument     = regexp.MustCompile(`(?is)<svg\b[^>]*>.*?</svg>`)
)

// ExtractBenchmarkArtifact extracts a renderable HTML or SVG artifact from a model's raw response.
// For pure SVG artifacts, it wraps the SVG in a responsive centered HTML container so it renders
// cleanly inside a sandboxed iframe.
func ExtractBenchmarkArtifact(rawResponse string, preferredType string) (renderedHTML string, kind string, artifactBytes int) {
	trimmed := strings.TrimSpace(rawResponse)
	if trimmed == "" {
		return "", BenchmarkArtifactText, 0
	}

	preferred := strings.ToLower(strings.TrimSpace(preferredType))

	// 1. Inspect fenced code blocks first.
	matches := reFencedCodeBlock.FindAllStringSubmatch(trimmed, -1)
	if len(matches) > 0 {
		// Prefer explicit matching fence language first.
		for _, m := range matches {
			lang := strings.ToLower(strings.TrimSpace(m[1]))
			content := strings.TrimSpace(m[2])
			if content == "" {
				continue
			}
			if preferred == BenchmarkOutputTypeSVG && (lang == "svg" || lang == "xml") && reSVGDocument.MatchString(content) {
				svg := reSVGDocument.FindString(content)
				return wrapSVGDocument(svg), BenchmarkArtifactSVG, len(svg)
			}
			if preferred == BenchmarkOutputTypeHTML && (lang == "html" || lang == "htm") {
				return content, BenchmarkArtifactHTML, len(content)
			}
		}

		// Auto-detect from fenced blocks.
		for _, m := range matches {
			lang := strings.ToLower(strings.TrimSpace(m[1]))
			content := strings.TrimSpace(m[2])
			if content == "" {
				continue
			}
			if lang == "svg" || (lang == "xml" && reSVGDocument.MatchString(content)) {
				if svg := reSVGDocument.FindString(content); svg != "" {
					return wrapSVGDocument(svg), BenchmarkArtifactSVG, len(svg)
				}
			}
			if lang == "html" || lang == "htm" {
				return content, BenchmarkArtifactHTML, len(content)
			}
			if reHTMLDocument.MatchString(content) {
				doc := reHTMLDocument.FindString(content)
				return doc, BenchmarkArtifactHTML, len(doc)
			}
			if reSVGDocument.MatchString(content) {
				svg := reSVGDocument.FindString(content)
				return wrapSVGDocument(svg), BenchmarkArtifactSVG, len(svg)
			}
		}
	}

	// 2. Fallback to raw HTML or SVG embedded directly in the response text.
	if preferred == BenchmarkOutputTypeSVG {
		if svg := reSVGDocument.FindString(trimmed); svg != "" {
			return wrapSVGDocument(svg), BenchmarkArtifactSVG, len(svg)
		}
	}
	if doc := reHTMLDocument.FindString(trimmed); doc != "" {
		return doc, BenchmarkArtifactHTML, len(doc)
	}
	if svg := reSVGDocument.FindString(trimmed); svg != "" {
		return wrapSVGDocument(svg), BenchmarkArtifactSVG, len(svg)
	}

	// 3. Plain text fallback (escaped cleanly so sandboxed iframe can still display it safely).
	return wrapPlainTextDocument(trimmed), BenchmarkArtifactText, len(trimmed)
}

func wrapSVGDocument(svg string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<style>
  html, body {
    margin: 0;
    padding: 0;
    width: 100%%;
    height: 100%%;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #ffffff;
    overflow: hidden;
  }
  svg {
    max-width: 100%%;
    max-height: 100%%;
    width: auto;
    height: auto;
    display: block;
  }
</style>
</head>
<body>
%s
</body>
</html>`, svg)
}

func wrapPlainTextDocument(text string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<style>
  body {
    margin: 0;
    padding: 16px;
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    font-size: 13px;
    line-height: 1.5;
    color: #1f2937;
    background: #f9fafb;
    white-space: pre-wrap;
    word-break: break-word;
  }
</style>
</head>
<body>%s</body>
</html>`, html.EscapeString(text))
}
