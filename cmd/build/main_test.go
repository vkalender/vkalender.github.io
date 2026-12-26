package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	dir := t.TempDir()
	if err := build("2024-12", dir); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		path string
		want []string
	}{
		{"index.html", []string{
			"december 2024", ">48</th>", ">1</th>", "Juldagen", "Julafton (afton)", "Nyårsafton (afton)",
			`href="2024/11/index.html"`, `href="2025/01/index.html"`,
			`<option value="2024" selected>`, `<option value="12" selected>`,
		}},
		{"2025/01/index.html", []string{
			"januari 2025", `href="../../2024/12/index.html"`, `href="../../2026/01/index.html"`,
			`href="../../index.html"`, `data-root="../../"`,
		}},
		{"1900/01/index.html", []string{`<span aria-disabled="true">‹ Föregående år</span>`, `<span aria-disabled="true">‹ Föregående månad</span>`}},
		{"2100/12/index.html", []string{`<span aria-disabled="true">Nästa månad ›</span>`, `<span aria-disabled="true">Nästa år ›</span>`}},
	}
	for _, tt := range tests {
		page, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(tt.path)))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range tt.want {
			if !strings.Contains(string(page), want) {
				t.Errorf("%s does not contain %q", tt.path, want)
			}
		}
	}
}

func TestBuildRejectsInvalidMonth(t *testing.T) {
	for _, month := range []string{"2024-13", "1899-12", "2101-01"} {
		if err := build(month, t.TempDir()); err == nil {
			t.Errorf("expected month %q to fail", month)
		}
	}
}
