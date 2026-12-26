//go:build integration

package convert

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/tileforge/octoconv-worker-pandoc/internal/sandbox"
)

// Use the same Landlock helper entry point as the deployed worker.
func TestMain(m *testing.M) {
	if sandbox.RunExecModeIfRequested(os.Args) {
		return
	}
	os.Exit(m.Run())
}

const sampleMarker = "OctoConvMarker"

func TestPandocImage(t *testing.T) {
	helper, err := sandbox.ResolveHelper(PandocSandboxDisabledEnv)
	if err != nil || len(helper) == 0 {
		t.Fatalf("need a confined engine: %v", err)
	}
	c := (&PandocConverter{}).WithSandbox(helper)
	t.Run("startup", func(t *testing.T) {
		if _, err := PandocPreflight(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	})
	sources := map[string][]byte{
		"md":    []byte("# Sample\n\nOctoConvMarker Пример\n"),
		"rst":   []byte("Sample\n======\n\nOctoConvMarker Пример\n"),
		"org":   []byte("* Sample\n\nOctoConvMarker Пример\n"),
		"latex": []byte("\\documentclass{article}\n\\begin{document}\nOctoConvMarker Пример\n\\end{document}\n"),
		"html":  []byte("<!doctype html><html><head><title>Sample</title></head><body><p>OctoConvMarker Пример</p></body></html>"),
	}
	for _, format := range []string{"docx", "epub"} {
		t.Run("fixture-"+format, func(t *testing.T) {
			sources[format] = imageResult(t, c, sources["md"], Pair{From: "md", To: format})
		})
	}
	for _, pair := range c.Pairs() {
		t.Run("convert/"+pair.From+"-"+pair.To, func(t *testing.T) {
			got := imageResult(t, c, sources[pair.From], pair)
			if pair.To == "docx" || pair.To == "epub" {
				got = imageResult(t, c, got, Pair{From: pair.To, To: "md"})
			}
			if !bytes.Contains(got, []byte(sampleMarker)) {
				t.Fatalf("lost sample text in %s output", pair.To)
			}
		})
	}
	renderer := PandocRenderConverter{PandocConverter: *c}
	for _, pair := range renderer.Pairs() {
		t.Run("render/"+pair.From, func(t *testing.T) {
			data := imageResult(t, renderer, sources[pair.From], pair)
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if b := img.Bounds(); b.Dx() != pandocRenderDefaultEdge || b.Dy() != pandocRenderDefaultEdge {
				t.Fatalf("unexpected preview bounds %v", b)
			}
		})
	}
}

func imageResult(t *testing.T, c Converter, input []byte, pair Pair) []byte {
	t.Helper()
	if len(input) == 0 {
		t.Fatalf("missing %s fixture", pair.From)
	}
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "in."+pair.From), filepath.Join(dir, "out."+pair.To)
	if err := os.WriteFile(src, input, 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.Convert(t.Context(), src, dst, nil); err != nil {
		t.Fatalf("%s to %s: %v", pair.From, pair.To, err)
	}
	data, err := os.ReadFile(dst)
	if err != nil || len(data) == 0 {
		t.Fatalf("empty %s result: %v", pair.To, err)
	}
	return data
}
