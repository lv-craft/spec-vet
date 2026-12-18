package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeGo(t *testing.T, dir, name, src string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAnalyzeFileCounts(t *testing.T) {
	dir := t.TempDir()
	src := `package p

// Soma soma dois números.
func Soma(a, b int) int {
	// comentário interno
	data := a + b // inline
	return data
}

func interna() int {
	result := 1
	return result
}
`
	path := writeGo(t, dir, "p.go", src)
	m, err := analyzeFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if m.DocExportedLines != 1 {
		t.Errorf("DocExportedLines = %d, quer 1", m.DocExportedLines)
	}
	if m.CommentLines != 2 || m.NonDocCommentLines != 1 {
		t.Errorf("CommentLines=%d NonDoc=%d, quer 2 e 1", m.CommentLines, m.NonDocCommentLines)
	}
	if m.InlineCommentLines != 1 {
		t.Errorf("InlineCommentLines = %d, quer 1", m.InlineCommentLines)
	}
	// data (decl+uso) + result (decl+uso) = 4 ocorrências genéricas.
	if m.GenericOccurrences != 4 {
		t.Errorf("GenericOccurrences = %d (%v), quer 4", m.GenericOccurrences, m.GenericByName)
	}
	if m.ExportedSymbolCount != 1 || m.ExportedSymbols[0] != "Soma" {
		t.Errorf("ExportedSymbols = %v, quer [Soma]", m.ExportedSymbols)
	}
	if m.LOC <= 0 || m.NonDocDensityPer100LOC <= 0 {
		t.Errorf("LOC=%d densidade=%.1f, quer ambos > 0", m.LOC, m.NonDocDensityPer100LOC)
	}
}

func TestSelectorAndPackageNotCounted(t *testing.T) {
	dir := t.TempDir()
	// "data" como seletor e nome de pacote não contam; só a variável local.
	src := "package data\n\ntype caixa struct{ data int }\n\nfunc f(c caixa) int {\n\tvalue := c.data\n\treturn value\n}\n"
	path := writeGo(t, dir, "p.go", src)
	m, err := analyzeFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// value decl+uso = 2; campo "data" da struct conta (foi introduzido).
	if m.GenericByName["value"] != 2 {
		t.Errorf("value = %d, quer 2 (%v)", m.GenericByName["value"], m.GenericByName)
	}
	if m.GenericByName["data"] != 1 {
		t.Errorf("data = %d, quer 1 (só o campo da struct) (%v)", m.GenericByName["data"], m.GenericByName)
	}
}

func TestAnalyzeDirSkipsTestsAndVendor(t *testing.T) {
	dir := t.TempDir()
	writeGo(t, dir, "a.go", "package p\n\nfunc A() {}\n")
	writeGo(t, dir, "a_test.go", "package p\n\nfunc TestA() {}\n")
	vendor := filepath.Join(dir, "vendor")
	if err := os.Mkdir(vendor, 0o755); err != nil {
		t.Fatal(err)
	}
	writeGo(t, vendor, "v.go", "package v\n\nfunc V() {}\n")

	report, err := analyze(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Files) != 1 {
		t.Fatalf("arquivos = %d, quer 1", len(report.Files))
	}
	if report.Aggregate.ExportedSymbolCount != 1 {
		t.Errorf("exportados = %d, quer 1", report.Aggregate.ExportedSymbolCount)
	}
}
