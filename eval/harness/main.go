// Command harness mede métricas determinísticas de estilo em código Go,
// conforme eval/PROTOCOL.md §6.2–6.3: LOC, comentários (total, doc de
// símbolo exportado separado, inline), densidade por 100 LOC, ocorrências
// de nomes genéricos da lista fechada por 100 identificadores (via AST) e
// símbolos exportados. Somente stdlib.
//
// Uso:
//
//	go run . [-json] [-include-tests] <diretório-ou-arquivo.go>
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// genericNames é a lista fechada do PROTOCOL.md §6.3. Alterar a lista exige
// emenda pública do protocolo e vale só para rodadas futuras.
var genericNames = map[string]bool{
	"data": true, "result": true, "value": true, "item": true,
	"temp": true, "obj": true, "info": true, "manager": true,
	"helper": true, "util": true,
}

// FileMetrics são as métricas de um arquivo .go (ou o agregado, com Path
// vazio). Definições físicas no PROTOCOL.md §6.2–6.3.
type FileMetrics struct {
	Path string `json:"path,omitempty"`

	TotalLines int `json:"total_lines"`
	BlankLines int `json:"blank_lines"`
	// LOC: linhas com código (exclui brancas e só-comentário). Linha de
	// código com comentário no fim conta como LOC e como inline.
	LOC int `json:"loc"`

	// CommentLines: linhas só de comentário.
	CommentLines int `json:"comment_lines"`
	// DocExportedLines: subconjunto de CommentLines que é doc comment de
	// símbolo exportado.
	DocExportedLines int `json:"doc_exported_lines"`
	// NonDocCommentLines: CommentLines - DocExportedLines.
	NonDocCommentLines int `json:"non_doc_comment_lines"`
	// InlineCommentLines: linhas de código com comentário ao final.
	InlineCommentLines int `json:"inline_comment_lines"`

	CommentDensityPer100LOC  float64        `json:"comment_density_per_100_loc"`
	NonDocDensityPer100LOC   float64        `json:"non_doc_density_per_100_loc"`
	InlineDensityPer100LOC   float64        `json:"inline_density_per_100_loc"`
	Identifiers              int            `json:"identifiers"`
	GenericOccurrences       int            `json:"generic_occurrences"`
	GenericPer100Identifiers float64        `json:"generic_per_100_identifiers"`
	GenericByName            map[string]int `json:"generic_by_name,omitempty"`
	ExportedSymbols          []string       `json:"exported_symbols,omitempty"`
	ExportedSymbolCount      int            `json:"exported_symbol_count"`
}

// Report é a saída completa: agregado + quebra por arquivo + erros de parse.
type Report struct {
	Root        string        `json:"root"`
	Files       []FileMetrics `json:"files"`
	Aggregate   FileMetrics   `json:"aggregate"`
	ParseErrors []string      `json:"parse_errors,omitempty"`
}

func main() {
	asJSON := flag.Bool("json", false, "emite JSON em vez de texto")
	includeTests := flag.Bool("include-tests", false, "inclui arquivos _test.go (padrão: exclui)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "uso: harness [-json] [-include-tests] <diretório-ou-arquivo.go>\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	report, err := analyze(flag.Arg(0), *includeTests)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(2)
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(2)
		}
	} else {
		printText(report)
	}

	if len(report.ParseErrors) > 0 {
		os.Exit(1)
	}
}

// analyze coleta os .go sob root (recursivo; pula vendor/ e diretórios
// ocultos) e calcula as métricas de cada um e o agregado.
func analyze(root string, includeTests bool) (*Report, error) {
	files, err := collectGoFiles(root, includeTests)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("nenhum arquivo .go encontrado em %s", root)
	}

	report := &Report{Root: root}
	agg := FileMetrics{GenericByName: map[string]int{}}
	for _, path := range files {
		m, err := analyzeFile(path)
		if err != nil {
			report.ParseErrors = append(report.ParseErrors, err.Error())
			continue
		}
		report.Files = append(report.Files, *m)
		addTo(&agg, m)
	}
	finalize(&agg)
	report.Aggregate = agg
	return report, nil
}

func collectGoFiles(root string, includeTests bool) ([]string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		if strings.HasSuffix(root, ".go") {
			return []string{root}, nil
		}
		return nil, fmt.Errorf("%s não é diretório nem arquivo .go", root)
	}
	var files []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && (name == "vendor" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		if !includeTests && strings.HasSuffix(name, "_test.go") {
			return nil
		}
		files = append(files, path)
		return nil
	})
	sort.Strings(files)
	return files, err
}

func analyzeFile(path string) (*FileMetrics, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	m := &FileMetrics{Path: path, GenericByName: map[string]int{}}

	// Linhas físicas: total e brancas vêm do fonte; linhas de código vêm
	// dos tokens (scanner), para não confundir "//" dentro de string com
	// comentário nem comentário de bloco com código.
	lines := strings.Split(string(src), "\n")
	// Arquivo terminando em \n gera um último elemento vazio que não é linha.
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	m.TotalLines = len(lines)
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			m.BlankLines++
		}
	}
	codeLines := codeLineSet(fset, path, src)
	m.LOC = len(codeLines)

	// Comentários: classifica cada linha física de cada grupo como
	// só-comentário ou inline (começa em linha de código).
	docLines := exportedDocLines(fset, file)
	commentOnly := map[int]bool{}
	inline := map[int]bool{}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			start := fset.Position(comment.Slash).Line
			end := fset.Position(comment.End()).Line
			for line := start; line <= end; line++ {
				if codeLines[line] {
					inline[line] = true
				} else {
					commentOnly[line] = true
				}
			}
		}
	}
	m.CommentLines = len(commentOnly)
	m.InlineCommentLines = len(inline)
	for line := range commentOnly {
		if docLines[line] {
			m.DocExportedLines++
		}
	}

	// Identificadores e nomes genéricos via AST.
	countIdentifiers(file, m)

	// Símbolos exportados de topo (funções, métodos, tipos, vars, consts).
	m.ExportedSymbols = exportedSymbols(file)
	sort.Strings(m.ExportedSymbols)

	finalize(m)
	return m, nil
}

// codeLineSet devolve o conjunto de linhas que contêm ao menos um token de
// código. Comentários são ignorados pelo scanner (sem ScanComments).
func codeLineSet(fset *token.FileSet, path string, src []byte) map[int]bool {
	tf := fset.File(token.Pos(1))
	// Reusa o arquivo já registrado pelo parser quando possível; senão,
	// registra um novo. O parser registrou com o mesmo nome/tamanho.
	if tf == nil || tf.Name() != path {
		tf = fset.AddFile(path, -1, len(src))
	}
	var s scanner.Scanner
	s.Init(tf, src, nil, 0)
	code := map[int]bool{}
	for {
		pos, tok, _ := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.SEMICOLON {
			// Ponto-e-vírgula inserido pode cair em linha sem código
			// próprio (ex.: fim de bloco); não marca linha sozinho.
			continue
		}
		code[tf.Position(pos).Line] = true
	}
	return code
}

// exportedDocLines devolve as linhas físicas dos doc comments de símbolos
// exportados: funções/métodos, declarações de tipo/var/const (doc do grupo
// quando algum símbolo do grupo é exportado, ou doc da spec exportada) e
// campos/métodos de interface exportados.
func exportedDocLines(fset *token.FileSet, file *ast.File) map[int]bool {
	docLines := map[int]bool{}
	mark := func(group *ast.CommentGroup) {
		if group == nil {
			return
		}
		for _, comment := range group.List {
			start := fset.Position(comment.Slash).Line
			end := fset.Position(comment.End()).Line
			for line := start; line <= end; line++ {
				docLines[line] = true
			}
		}
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.IsExported() {
				mark(d.Doc)
			}
		case *ast.GenDecl:
			groupExported := false
			for _, spec := range d.Specs {
				switch sp := spec.(type) {
				case *ast.TypeSpec:
					if sp.Name.IsExported() {
						groupExported = true
						mark(sp.Doc)
					}
					markExportedFieldDocs(sp.Type, mark)
				case *ast.ValueSpec:
					for _, name := range sp.Names {
						if name.IsExported() {
							groupExported = true
							mark(sp.Doc)
							break
						}
					}
				}
			}
			if groupExported {
				mark(d.Doc)
			}
		}
	}
	return docLines
}

// markExportedFieldDocs marca doc de campos exportados de struct e métodos
// exportados de interface dentro de uma declaração de tipo.
func markExportedFieldDocs(expr ast.Expr, mark func(*ast.CommentGroup)) {
	ast.Inspect(expr, func(n ast.Node) bool {
		field, ok := n.(*ast.Field)
		if !ok {
			return true
		}
		for _, name := range field.Names {
			if name.IsExported() {
				mark(field.Doc)
				break
			}
		}
		return true
	})
}

// countIdentifiers conta identificadores do AST e ocorrências da lista
// fechada. Exclui o nome do pacote, seletores (x.Campo: o nome após o ponto
// não foi introduzido neste trecho) e "_".
func countIdentifiers(file *ast.File, m *FileMetrics) {
	var walk func(n ast.Node)
	visit := func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.SelectorExpr:
			// Só desce no X; Sel não conta.
			walk(node.X)
			return false
		case *ast.Ident:
			if node.Name == "_" || node == file.Name {
				return false
			}
			m.Identifiers++
			if genericNames[strings.ToLower(node.Name)] {
				m.GenericOccurrences++
				m.GenericByName[strings.ToLower(node.Name)]++
			}
			return false
		}
		return true
	}
	walk = func(n ast.Node) {
		if n != nil {
			ast.Inspect(n, visit)
		}
	}
	// Inspeciona declarações (não o arquivo inteiro, para o nome do pacote
	// nem entrar — a exclusão acima é cinto e suspensório).
	for _, decl := range file.Decls {
		ast.Inspect(decl, visit)
	}
}

// exportedSymbols lista símbolos exportados de topo: funções e métodos pelo
// nome, tipos, vars e consts. Métodos entram como "Tipo.Método" quando o
// receiver é simples; senão, só o nome do método.
func exportedSymbols(file *ast.File) []string {
	var symbols []string
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			if d.Recv != nil && len(d.Recv.List) > 0 {
				if recv := receiverName(d.Recv.List[0].Type); recv != "" {
					symbols = append(symbols, recv+"."+d.Name.Name)
					continue
				}
			}
			symbols = append(symbols, d.Name.Name)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch sp := spec.(type) {
				case *ast.TypeSpec:
					if sp.Name.IsExported() {
						symbols = append(symbols, sp.Name.Name)
					}
				case *ast.ValueSpec:
					for _, name := range sp.Names {
						if name.IsExported() {
							symbols = append(symbols, name.Name)
						}
					}
				}
			}
		}
	}
	return symbols
}

func receiverName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return receiverName(t.X)
	case *ast.IndexExpr: // receiver genérico: Caixa[T]
		return receiverName(t.X)
	case *ast.IndexListExpr:
		return receiverName(t.X)
	}
	return ""
}

func addTo(agg, m *FileMetrics) {
	agg.TotalLines += m.TotalLines
	agg.BlankLines += m.BlankLines
	agg.LOC += m.LOC
	agg.CommentLines += m.CommentLines
	agg.DocExportedLines += m.DocExportedLines
	agg.InlineCommentLines += m.InlineCommentLines
	agg.Identifiers += m.Identifiers
	agg.GenericOccurrences += m.GenericOccurrences
	for name, n := range m.GenericByName {
		agg.GenericByName[name] += n
	}
	agg.ExportedSymbols = append(agg.ExportedSymbols, m.ExportedSymbols...)
}

// finalize calcula os campos derivados (densidades, não-doc, contagem de
// exportados). Densidade com LOC=0 é 0, nunca NaN/Inf.
func finalize(m *FileMetrics) {
	m.NonDocCommentLines = m.CommentLines - m.DocExportedLines
	m.ExportedSymbolCount = len(m.ExportedSymbols)
	if m.LOC > 0 {
		m.CommentDensityPer100LOC = per100(m.CommentLines, m.LOC)
		m.NonDocDensityPer100LOC = per100(m.NonDocCommentLines, m.LOC)
		m.InlineDensityPer100LOC = per100(m.InlineCommentLines, m.LOC)
	}
	if m.Identifiers > 0 {
		m.GenericPer100Identifiers = per100(m.GenericOccurrences, m.Identifiers)
	}
	if len(m.GenericByName) == 0 {
		m.GenericByName = nil
	}
}

func per100(n, denom int) float64 {
	return float64(n) * 100 / float64(denom)
}

func printText(report *Report) {
	fmt.Printf("spec-vet harness — métricas determinísticas (PROTOCOL.md §6.2–6.3)\n")
	fmt.Printf("raiz: %s · arquivos: %d\n\n", report.Root, len(report.Files))
	for _, f := range report.Files {
		printMetrics(f.Path, f)
		fmt.Println()
	}
	printMetrics("AGREGADO", report.Aggregate)
	if len(report.ParseErrors) > 0 {
		fmt.Println("\nerros de parse:")
		for _, e := range report.ParseErrors {
			fmt.Println("  -", e)
		}
	}
}

func printMetrics(title string, m FileMetrics) {
	fmt.Println(title)
	fmt.Printf("  linhas: total=%d brancas=%d LOC=%d\n", m.TotalLines, m.BlankLines, m.LOC)
	fmt.Printf("  comentários: total=%d (doc exportado=%d, não-doc=%d) inline=%d\n",
		m.CommentLines, m.DocExportedLines, m.NonDocCommentLines, m.InlineCommentLines)
	fmt.Printf("  densidade/100 LOC: total=%.1f não-doc=%.1f inline=%.1f\n",
		m.CommentDensityPer100LOC, m.NonDocDensityPer100LOC, m.InlineDensityPer100LOC)
	fmt.Printf("  identificadores=%d genéricos=%d (%.1f/100 identificadores)%s\n",
		m.Identifiers, m.GenericOccurrences, m.GenericPer100Identifiers, genericBreakdown(m.GenericByName))
	fmt.Printf("  símbolos exportados=%d%s\n", m.ExportedSymbolCount, symbolList(m.ExportedSymbols))
}

func genericBreakdown(byName map[string]int) string {
	if len(byName) == 0 {
		return ""
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, fmt.Sprintf("%s×%d", name, byName[name]))
	}
	return " [" + strings.Join(parts, " ") + "]"
}

func symbolList(symbols []string) string {
	if len(symbols) == 0 {
		return ""
	}
	sorted := append([]string(nil), symbols...)
	sort.Strings(sorted)
	return " [" + strings.Join(sorted, " ") + "]"
}
