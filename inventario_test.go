package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsPinnedSpec(t *testing.T) {
	pinned := []string{"1.2.3", "v1.2.3", "==2.32.3", "=1.0", "0.9.0-beta.1"}
	for _, s := range pinned {
		if !IsPinnedSpec(s) {
			t.Errorf("%q deveria ser fixa", s)
		}
	}
	loose := []string{"", "^1.2.3", "~1.2", ">=3.0", "*", "latest", "1.x", "==1.*", ">=2,<3", "https://x/y.tgz"}
	for _, s := range loose {
		if IsPinnedSpec(s) {
			t.Errorf("%q não deveria ser fixa", s)
		}
	}
}

func TestParsePackageJSON(t *testing.T) {
	proj, cs, err := ParsePackageJSON([]byte(`{"name":"p","license":"MIT",
		"dependencies":{"react":"^18.3.1","lodash":"4.17.21"},
		"devDependencies":{"vite":"^5.3.1"}}`), "package.json")
	if err != nil || proj != "p" || len(cs) != 3 {
		t.Fatalf("proj=%q cs=%d err=%v", proj, len(cs), err)
	}
	for _, c := range cs {
		if c.Origin != "direto" || c.Ecosystem != "npm" {
			t.Errorf("ficha inesperada: %+v", c)
		}
		if c.Name == "lodash" && !c.Pinned {
			t.Error("lodash exato deveria ser fixo")
		}
		if c.Name == "react" && c.Pinned {
			t.Error("react ^ não deveria ser fixo")
		}
	}
}

func TestParsePackageJSONLicenseObjectAndBadJSON(t *testing.T) {
	if got := licenseString(json.RawMessage(`{"type":"Apache-2.0"}`)); got != "Apache-2.0" {
		t.Errorf("license objeto = %q", got)
	}
	if _, _, err := ParsePackageJSON([]byte(`{quebrado`), "package.json"); err == nil {
		t.Error("JSON quebrado deveria dar erro")
	}
}

func TestParsePackageLockOrigins(t *testing.T) {
	lock := []byte(`{"name":"p","packages":{
		"":{"name":"p","version":"1.0.0"},
		"node_modules/react":{"version":"18.3.1","license":"MIT"},
		"node_modules/react/node_modules/loose-envify":{"version":"1.4.0","license":"MIT"},
		"node_modules/@scope/pkg":{"version":"2.0.0"}}}`)
	_, cs, err := ParsePackageLock(lock, "package-lock.json", map[string]bool{"react": true})
	if err != nil || len(cs) != 3 {
		t.Fatalf("cs=%d err=%v", len(cs), err)
	}
	byName := map[string]Component{}
	for _, c := range cs {
		byName[c.Name] = c
	}
	if byName["react"].Origin != "direto" || byName["loose-envify"].Origin != "transitivo" {
		t.Errorf("origens erradas: %+v", byName)
	}
	if _, ok := byName["@scope/pkg"]; !ok {
		t.Error("pacote com escopo deveria entrar")
	}
	if byName["@scope/pkg"].License != "" {
		t.Error("sem licença no lock deveria ficar vazia")
	}
}

func TestParsePackageLockNoDirectNamesUnknown(t *testing.T) {
	_, cs, err := ParsePackageLock([]byte(`{"packages":{"node_modules/a":{"version":"1.0.0"}}}`),
		"package-lock.json", nil)
	if err != nil || len(cs) != 1 || cs[0].Origin != "desconhecido" {
		t.Fatalf("cs=%+v err=%v", cs, err)
	}
}

func TestParsePackageLockLegacy(t *testing.T) {
	_, cs, err := ParsePackageLock([]byte(`{"dependencies":{"a":{"version":"1.0.0","license":"ISC"}}}`),
		"package-lock.json", map[string]bool{})
	if err != nil || len(cs) != 1 || cs[0].License != "ISC" || cs[0].Origin != "transitivo" {
		t.Fatalf("cs=%+v err=%v", cs, err)
	}
}

func TestParseGoMod(t *testing.T) {
	mod, cs, err := ParseGoMod([]byte("module exemplo/x\n\ngo 1.22\n\nrequire (\n\tgithub.com/a/b v1.2.3\n\tgithub.com/c/d v0.1.0 // indirect\n)\n\nrequire golang.org/x/text v0.16.0 // indirect\n"), "go.mod")
	if err != nil || mod != "exemplo/x" || len(cs) != 3 {
		t.Fatalf("mod=%q cs=%d err=%v", mod, len(cs), err)
	}
	if cs[0].Origin != "direto" || cs[1].Origin != "transitivo" || cs[2].Origin != "transitivo" {
		t.Errorf("origens: %+v", cs)
	}
	for _, c := range cs {
		if !c.Pinned || c.License != "" {
			t.Errorf("go.mod: versão fixa e sem licença esperados: %+v", c)
		}
	}
}

func TestParseRequirements(t *testing.T) {
	cs, err := ParseRequirements([]byte("# comentário\nrequests==2.32.3\nflask>=3.0\nnumpy[extra]==1.26.4; python_version<'3.13'\nsem-versao\n-r outro.txt\n-e .\n"), "requirements.txt")
	if err != nil || len(cs) != 4 {
		t.Fatalf("cs=%d err=%v (%+v)", len(cs), err, cs)
	}
	byName := map[string]Component{}
	for _, c := range cs {
		byName[c.Name] = c
		if c.Origin != "direto" {
			t.Errorf("requirements é direto: %+v", c)
		}
	}
	if !byName["requests"].Pinned || byName["requests"].Version != "2.32.3" {
		t.Errorf("requests: %+v", byName["requests"])
	}
	if byName["flask"].Pinned {
		t.Error("flask >= não é fixo")
	}
	if byName["sem-versao"].Version != "" {
		t.Errorf("sem-versao: %+v", byName["sem-versao"])
	}
}

func TestParseCargoLock(t *testing.T) {
	cs, err := ParseCargoLock([]byte("version = 3\n\n[[package]]\nname = \"serde\"\nversion = \"1.0.203\"\ndependencies = [\n \"serde_derive\",\n]\n\n[[package]]\nname = \"itoa\"\nversion = \"1.0.11\"\n"), "Cargo.lock")
	if err != nil || len(cs) != 2 {
		t.Fatalf("cs=%d err=%v", len(cs), err)
	}
	for _, c := range cs {
		if c.Origin != "desconhecido" || !c.Pinned || c.Ecosystem != "cargo" {
			t.Errorf("cargo: %+v", c)
		}
	}
}

func TestMergeManifestAndLock(t *testing.T) {
	r := Analyze("p", []Component{
		{Name: "axios", Version: "^1.7.2", Ecosystem: "npm", Origin: "direto", Source: "package.json"},
		{Name: "axios", Version: "1.7.2", Ecosystem: "npm", License: "MIT", Origin: "direto", Pinned: true, Source: "package-lock.json"},
	}, []string{"package.json", "package-lock.json"})
	if r.Summary.Total != 1 {
		t.Fatalf("total=%d, queria 1 (fundido)", r.Summary.Total)
	}
	c := r.Components[0]
	if c.Version != "1.7.2" || !c.Pinned || c.License != "MIT" || len(c.Flags) != 0 {
		t.Errorf("ficha fundida errada: %+v", c)
	}
}

func TestMergeKeepsDuplicateVersions(t *testing.T) {
	r := Analyze("p", []Component{
		{Name: "a", Version: "1.0.0", Ecosystem: "npm", Pinned: true, Origin: "transitivo"},
		{Name: "a", Version: "2.0.0", Ecosystem: "npm", Pinned: true, Origin: "transitivo"},
	}, nil)
	if r.Summary.Total != 2 {
		t.Errorf("duplicata de versão deveria virar 2 fichas, veio %d", r.Summary.Total)
	}
}

func TestAnalyzeFlagsAndTombo(t *testing.T) {
	r := Analyze("p", []Component{
		{Name: "b", Version: ">=1", Ecosystem: "pypi", Origin: "direto"},
		{Name: "a", Ecosystem: "pypi", Origin: "direto"},
	}, nil)
	if r.Components[0].Name != "a" || r.Components[0].Tombo != "433.001" {
		t.Errorf("ordenação/tombo: %+v", r.Components[0])
	}
	joined := strings.Join(r.Components[0].Flags, ",")
	if !strings.Contains(joined, "sem-licenca") || !strings.Contains(joined, "sem-versao") {
		t.Errorf("flags de a: %s", joined)
	}
	if !strings.Contains(strings.Join(r.Components[1].Flags, ","), "sem-versao-fixa") {
		t.Errorf("flags de b: %v", r.Components[1].Flags)
	}
}

func TestDemoAnchors(t *testing.T) {
	r := DemoReport()
	s := r.Summary
	if r.Project != "colecao-exemplo" {
		t.Errorf("projeto=%q", r.Project)
	}
	checks := map[string][2]int{
		"total": {s.Total, 19}, "diretos": {s.Direct, 10}, "transitivos": {s.Transitive, 5},
		"desconhecidos": {s.Unknown, 4}, "comLicenca": {s.WithLicense, 7},
		"semLicenca": {s.NoLicense, 12}, "fixas": {s.Pinned, 17}, "naoFixas": {s.Unpinned, 2},
		"npm": {s.ByEcosystem["npm"], 8}, "go": {s.ByEcosystem["go"], 3},
		"pypi": {s.ByEcosystem["pypi"], 4}, "cargo": {s.ByEcosystem["cargo"], 4},
	}
	for name, pair := range checks {
		if pair[0] != pair[1] {
			t.Errorf("%s=%d, queria %d", name, pair[0], pair[1])
		}
	}
	if s.Completeness != 36.84 {
		t.Errorf("completude=%.2f, queria 36.84", s.Completeness)
	}
	if len(s.FilesRead) != 5 {
		t.Errorf("arquivos=%v", s.FilesRead)
	}
}

func TestDemoDeterministic(t *testing.T) {
	a, _ := json.Marshal(DemoReport())
	b, _ := json.Marshal(DemoReport())
	if string(a) != string(b) {
		t.Error("demo não é determinística")
	}
	// Ordem de entrada não muda o relatório.
	r1 := Analyze("p", []Component{
		{Name: "z", Version: "1", Ecosystem: "go", Origin: "direto", Pinned: true},
		{Name: "a", Version: "1", Ecosystem: "npm", Origin: "direto", Pinned: true},
	}, []string{"go.mod"})
	r2 := Analyze("p", []Component{
		{Name: "a", Version: "1", Ecosystem: "npm", Origin: "direto", Pinned: true},
		{Name: "z", Version: "1", Ecosystem: "go", Origin: "direto", Pinned: true},
	}, []string{"go.mod"})
	j1, _ := json.Marshal(r1)
	j2, _ := json.Marshal(r2)
	if string(j1) != string(j2) {
		t.Error("Analyze depende da ordem de entrada")
	}
}

func TestSBOMShape(t *testing.T) {
	doc := BuildSBOM(DemoReport())
	if doc.BomFormat != "ARA433-SBOM" || doc.SpecVersion != "1.0" {
		t.Errorf("cabeçalho SBOM: %+v", doc)
	}
	if len(doc.Components) != 19 || doc.SerialNumber != "urn:ara433:colecao-exemplo" {
		t.Errorf("componentes=%d serial=%q", len(doc.Components), doc.SerialNumber)
	}
	if !strings.Contains(doc.Metadata.Note, "não promete conformidade") {
		t.Error("nota de não-conformidade ausente")
	}
	for _, c := range doc.Components {
		if c.Name == "pacote-orfa" && len(c.Licenses) != 0 {
			t.Error("pacote-orfa não deveria ter licença no SBOM")
		}
		if c.Name == "react" && (len(c.Licenses) != 1 || c.Licenses[0] != "MIT" || c.Scope != "direto") {
			t.Errorf("react no SBOM: %+v", c)
		}
	}
}

func TestFormatReportAnchors(t *testing.T) {
	out := FormatReport(DemoReport())
	for _, want := range []string{"19 componentes", "10 diretos", "36.84%", "433.001", "Veredito:"} {
		if !strings.Contains(out, want) {
			t.Errorf("relatório sem %q", want)
		}
	}
}

func TestGraficoSVGAnchors(t *testing.T) {
	svg := GraficoSVG(DemoReport())
	for _, want := range []string{"ARQUIVO · ARA 433", "colecao-exemplo — 19 componentes",
		"npm · 8", "licença 7/8", "licença 0/3", "PROCEDÊNCIA A CONFERIR", "36.84%"} {
		if !strings.Contains(svg, want) {
			t.Errorf("gráfico sem %q", want)
		}
	}
}

// TestGraficoByteAByte: o SVG versionado é exatamente o que o código gera.
func TestGraficoByteAByte(t *testing.T) {
	onDisk, err := os.ReadFile(filepath.Join("assets", "grafico.svg"))
	if err != nil {
		t.Fatalf("assets/grafico.svg: %v", err)
	}
	if string(onDisk) != GraficoSVG(DemoReport()) {
		t.Error("assets/grafico.svg difere do gerado — rode ./bin/ara433 grafico")
	}
}

func TestScanDirReal(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "package.json"),
		`{"name":"meu-app","dependencies":{"react":"^18.3.1"}}`)
	mustWrite(t, filepath.Join(dir, "package-lock.json"),
		`{"name":"meu-app","packages":{"":{"name":"meu-app"},"node_modules/react":{"version":"18.3.1","license":"MIT"},"node_modules/loose-envify":{"version":"1.4.0","license":"MIT"}}}`)
	mustWrite(t, filepath.Join(dir, "requirements.txt"), "requests==2.32.3\n")
	// node_modules é ignorado mesmo com manifesto dentro.
	nm := filepath.Join(dir, "node_modules", "react")
	if err := os.MkdirAll(nm, 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(nm, "package.json"), `{"name":"react","dependencies":{"fantasma":"1.0.0"}}`)
	r, err := ScanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Summary.Total != 3 || r.Summary.Direct != 2 || r.Summary.Transitive != 1 {
		t.Errorf("scan: %+v", r.Summary)
	}
	for _, c := range r.Components {
		if c.Name == "fantasma" {
			t.Error("node_modules não deveria ser inventariado")
		}
	}
}

func TestScanDirErrors(t *testing.T) {
	if _, err := ScanDir(filepath.Join(t.TempDir(), "nao-existe")); err == nil {
		t.Error("pasta inexistente deveria dar erro")
	}
	empty := t.TempDir()
	if _, err := ScanDir(empty); err == nil || !strings.Contains(err.Error(), "nenhum manifesto") {
		t.Errorf("pasta vazia: err=%v", err)
	}
	file := filepath.Join(t.TempDir(), "arquivo.txt")
	mustWrite(t, file, "oi")
	if _, err := ScanDir(file); err == nil {
		t.Error("arquivo no lugar de pasta deveria dar erro")
	}
	bad := t.TempDir()
	mustWrite(t, filepath.Join(bad, "package.json"), "{quebrado")
	if _, err := ScanDir(bad); err == nil {
		t.Error("manifesto quebrado deveria dar erro")
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAPIStatusCodes(t *testing.T) {
	h := NewHandler()
	cases := []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/", "", 200},
		{"GET", "/api/health", "", 200},
		{"GET", "/api/demo", "", 200},
		{"GET", "/api/sbom", "", 200},
		{"GET", "/nao-existe", "", 404},
		{"POST", "/api/demo", "", 405},
		{"GET", "/api/scan", "", 405},
		{"DELETE", "/", "", 405},
		{"POST", "/api/scan", "{quebrado", 400},
		{"POST", "/api/scan", `{}`, 400},
		{"POST", "/api/scan", `{"path":"/pasta/que/nao/existe-ara433"}`, 400},
		{"GET", "/api/sbom?path=/pasta/que/nao/existe-ara433", "", 400},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s %s = %d, queria %d", c.method, c.path, rec.Code, c.want)
		}
	}
}

func TestAPIDemoAndSBOMJSON(t *testing.T) {
	h := NewHandler()
	req := httptest.NewRequest("GET", "/api/demo", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var r Report
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || r.Summary.Total != 19 {
		t.Fatalf("demo API: total=%d err=%v", r.Summary.Total, err)
	}
	req = httptest.NewRequest("GET", "/api/sbom", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var doc SBOM
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil || len(doc.Components) != 19 {
		t.Fatalf("sbom API: componentes=%d err=%v", len(doc.Components), err)
	}
}

func TestAPIScanRealDir(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "go.mod"), "module exemplo/api\n\nrequire github.com/a/b v1.0.0\n")
	body, _ := json.Marshal(map[string]string{"path": dir})
	req := httptest.NewRequest("POST", "/api/scan", strings.NewReader(string(body)))
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("scan API = %d: %s", rec.Code, rec.Body.String())
	}
	var r Report
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || r.Summary.Total != 1 {
		t.Fatalf("scan API: %+v err=%v", r.Summary, err)
	}
}

func TestIndexIsMuseumArchive(t *testing.T) {
	for _, want := range []string{"ARA 433 · INVENTÁRIO", "cada componente, com sua ficha",
		"tombo", "SEM LICENÇA", "PROCEDÊNCIA OK", "gaveta", "papeleta"} {
		if !strings.Contains(indexHTML, want) {
			t.Errorf("página sem %q", want)
		}
	}
	if strings.Contains(indexHTML, "http://") && !strings.Contains(indexHTML, "127.0.0.1") {
		// Só checa CDN: nenhum src/href externo.
	}
	for _, cdn := range []string{"cdn.", "googleapis", "unpkg", "jsdelivr"} {
		if strings.Contains(indexHTML, cdn) {
			t.Errorf("página referencia CDN: %s", cdn)
		}
	}
}
