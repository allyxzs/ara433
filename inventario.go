// ARA 433 — Inventário: SBOM local a partir de manifestos e lockfiles
// que já estão no disco. Família 4xx: ferramenta de dev local e privada.
// 100% local, sem rede: nada é consultado em registro algum.
package main

import (
	"fmt"
	"sort"
	"strings"
)

// Component é uma peça do acervo: um componente inventariado.
type Component struct {
	Tombo     string   `json:"tombo"` // número de tombo, ex.: "433.001"
	Name      string   `json:"name"`
	Version   string   `json:"version"`   // versão resolvida ou especificação declarada
	Ecosystem string   `json:"ecosystem"` // npm | go | pypi | cargo
	License   string   `json:"license"`   // declarada no manifesto; "" = não declarada
	Origin    string   `json:"origin"`    // direto | transitivo | desconhecido
	Pinned    bool     `json:"pinned"`    // versão fixa (exata/resolvida em lockfile)
	Source    string   `json:"source"`    // arquivo de onde a ficha veio
	Flags     []string `json:"flags"`     // sem-licenca | sem-versao-fixa | sem-versao
}

type Summary struct {
	Total        int            `json:"total"`
	Direct       int            `json:"direct"`
	Transitive   int            `json:"transitive"`
	Unknown      int            `json:"unknownOrigin"`
	WithLicense  int            `json:"withLicense"`
	NoLicense    int            `json:"noLicense"`
	Pinned       int            `json:"pinned"`
	Unpinned     int            `json:"unpinned"`
	ByEcosystem  map[string]int `json:"byEcosystem"`
	ByLicense    map[string]int `json:"byLicense"`
	FilesRead    []string       `json:"filesRead"`
	Completeness float64        `json:"completeness"` // % de fichas com licença E versão fixa
}

type Report struct {
	Project    string      `json:"project"`
	Components []Component `json:"components"`
	Summary    Summary     `json:"summary"`
	Findings   []string    `json:"findings"`
	Verdict    string      `json:"verdict"`
}

// Analyze ordena, numera os tombos, marca flags e resume. Determinístico:
// a mesma entrada (em qualquer ordem) produz o mesmo relatório.
func Analyze(project string, comps []Component, files []string) Report {
	merged := mergeComponents(comps)
	sort.Slice(merged, func(i, j int) bool {
		a, b := merged[i], merged[j]
		if a.Ecosystem != b.Ecosystem {
			return a.Ecosystem < b.Ecosystem
		}
		if strings.ToLower(a.Name) != strings.ToLower(b.Name) {
			return strings.ToLower(a.Name) < strings.ToLower(b.Name)
		}
		return a.Version < b.Version
	})
	sum := Summary{ByEcosystem: map[string]int{}, ByLicense: map[string]int{}, FilesRead: append([]string{}, files...)}
	sort.Strings(sum.FilesRead)
	complete := 0
	for i := range merged {
		c := &merged[i]
		c.Tombo = fmt.Sprintf("433.%03d", i+1)
		c.Flags = flagsFor(*c)
		sum.Total++
		sum.ByEcosystem[c.Ecosystem]++
		switch c.Origin {
		case "direto":
			sum.Direct++
		case "transitivo":
			sum.Transitive++
		default:
			c.Origin = "desconhecido"
			sum.Unknown++
		}
		if c.License != "" {
			sum.WithLicense++
			sum.ByLicense[c.License]++
		} else {
			sum.NoLicense++
		}
		if c.Pinned {
			sum.Pinned++
		} else {
			sum.Unpinned++
		}
		if c.License != "" && c.Pinned {
			complete++
		}
	}
	if sum.Total > 0 {
		sum.Completeness = round2(100 * float64(complete) / float64(sum.Total))
	}
	if merged == nil {
		merged = []Component{}
	}
	r := Report{Project: project, Components: merged, Summary: sum}
	r.Findings = findings(r)
	r.Verdict = verdict(r)
	return r
}

func flagsFor(c Component) []string {
	flags := []string{}
	if c.License == "" {
		flags = append(flags, "sem-licenca")
	}
	if c.Version == "" {
		flags = append(flags, "sem-versao")
	} else if !c.Pinned {
		flags = append(flags, "sem-versao-fixa")
	}
	return flags
}

// mergeComponents funde fichas do mesmo componente vindas de manifesto e
// lockfile (ex.: package.json declara ^1.7.2, o lock resolve 1.7.2 com
// licença): fica a versão resolvida/fixa, a licença conhecida e a origem
// mais informativa (direto > transitivo > desconhecido).
func mergeComponents(in []Component) []Component {
	type key struct{ eco, name string }
	byKey := map[key]*Component{}
	var order []key
	originRank := map[string]int{"direto": 3, "transitivo": 2, "desconhecido": 1, "": 0}
	for _, c := range in {
		k := key{c.Ecosystem, strings.ToLower(c.Name)}
		cur, ok := byKey[k]
		if !ok {
			cp := c
			byKey[k] = &cp
			order = append(order, k)
			continue
		}
		// Versões resolvidas distintas do mesmo nome (duplicata real no
		// lock) não fundem: viram ficha própria com sufixo de chave.
		if cur.Pinned && c.Pinned && cur.Version != "" && c.Version != "" && cur.Version != c.Version {
			k2 := key{c.Ecosystem, strings.ToLower(c.Name) + "@" + c.Version}
			if _, dup := byKey[k2]; !dup {
				cp := c
				byKey[k2] = &cp
				order = append(order, k2)
			}
			continue
		}
		if c.Pinned && !cur.Pinned {
			cur.Version, cur.Pinned, cur.Source = c.Version, true, c.Source
		} else if cur.Version == "" && c.Version != "" {
			cur.Version = c.Version
			cur.Pinned = c.Pinned
		}
		if cur.License == "" {
			cur.License = c.License
		}
		if originRank[c.Origin] > originRank[cur.Origin] {
			cur.Origin = c.Origin
		}
	}
	out := make([]Component, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	return out
}

func findings(r Report) []string {
	s := r.Summary
	out := []string{}
	if s.NoLicense > 0 {
		names := []string{}
		for _, c := range r.Components {
			if c.License == "" && len(names) < 4 {
				names = append(names, c.Name)
			}
		}
		out = append(out, fmt.Sprintf("%d de %d fichas sem licença declarada no manifesto/lockfile (ex.: %s) — go.mod, requirements.txt e Cargo.lock não declaram licença, então a ausência aqui é do arquivo, não prova de que o componente não tenha licença.",
			s.NoLicense, s.Total, strings.Join(names, ", ")))
	}
	if s.Unpinned > 0 {
		names := []string{}
		for _, c := range r.Components {
			if !c.Pinned && len(names) < 4 {
				names = append(names, c.Name+" "+strings.TrimSpace(c.Version))
			}
		}
		out = append(out, fmt.Sprintf("%d componente(s) sem versão fixa (%s): o que instala hoje pode não ser o que instala amanhã.",
			s.Unpinned, strings.Join(names, ", ")))
	}
	if s.Unknown > 0 {
		out = append(out, fmt.Sprintf("%d componente(s) com origem desconhecida: o arquivo lido (ex.: Cargo.lock sozinho) não diz se são diretos ou transitivos.", s.Unknown))
	}
	if len(out) == 0 && s.Total > 0 {
		out = append(out, "Acervo completo: toda ficha tem licença declarada e versão fixa.")
	}
	return out
}

func verdict(r Report) string {
	s := r.Summary
	switch {
	case s.Total == 0:
		return "Gaveta vazia: nenhum componente inventariado."
	case s.Completeness >= 90:
		return "Acervo bem fichado: procedência quase completa."
	case s.Completeness >= 50:
		return "Acervo fichado, com lacunas de procedência para conferir."
	default:
		return "Acervo inventariado, mas a procedência pede conferência ficha a ficha."
	}
}

func round2(x float64) float64 {
	return float64(int(x*100+0.5)) / 100
}

// --- SBOM (formato próprio, inspirado em CycloneDX, sem prometer conformidade) ---

type SBOMComponent struct {
	BomRef    string   `json:"bom-ref"`
	Type      string   `json:"type"`
	Name      string   `json:"name"`
	Version   string   `json:"version,omitempty"`
	Ecosystem string   `json:"ecosystem"`
	Licenses  []string `json:"licenses,omitempty"`
	Scope     string   `json:"scope"` // direto | transitivo | desconhecido
	Pinned    bool     `json:"pinned"`
	Source    string   `json:"source"`
	Flags     []string `json:"flags"`
}

type SBOM struct {
	BomFormat    string `json:"bomFormat"`    // "ARA433-SBOM"
	SpecVersion  string `json:"specVersion"`  // "1.0"
	SerialNumber string `json:"serialNumber"` // tombo do projeto
	Metadata     struct {
		Project string   `json:"project"`
		Tool    string   `json:"tool"`
		Note    string   `json:"note"`
		Files   []string `json:"filesRead"`
	} `json:"metadata"`
	Components []SBOMComponent `json:"components"`
	Summary    Summary         `json:"summary"`
	Findings   []string        `json:"findings"`
}

// BuildSBOM monta o documento SBOM determinístico (sem relógio: o mesmo
// inventário gera o mesmo documento, byte a byte).
func BuildSBOM(r Report) SBOM {
	var doc SBOM
	doc.BomFormat = "ARA433-SBOM"
	doc.SpecVersion = "1.0"
	doc.SerialNumber = "urn:ara433:" + slug(r.Project)
	doc.Metadata.Project = r.Project
	doc.Metadata.Tool = "ARA 433 Inventário (local, sem rede)"
	doc.Metadata.Note = "Formato próprio inspirado em CycloneDX; não promete conformidade com a especificação."
	doc.Metadata.Files = r.Summary.FilesRead
	doc.Components = []SBOMComponent{}
	for _, c := range r.Components {
		sc := SBOMComponent{
			BomRef: "urn:ara433:" + c.Tombo, Type: "library", Name: c.Name,
			Version: c.Version, Ecosystem: c.Ecosystem, Scope: c.Origin,
			Pinned: c.Pinned, Source: c.Source, Flags: c.Flags,
		}
		if c.License != "" {
			sc.Licenses = []string{c.License}
		}
		doc.Components = append(doc.Components, sc)
	}
	doc.Summary = r.Summary
	doc.Findings = r.Findings
	return doc
}

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '_' || r == '/' || r == '.' || r == '-':
			b.WriteByte('-')
		}
	}
	if b.Len() == 0 {
		return "projeto"
	}
	return b.String()
}

// FormatReport é o relatório de texto da CLI: fichas em linhas de tombo.
func FormatReport(r Report) string {
	var b strings.Builder
	s := r.Summary
	fmt.Fprintf(&b, "ARA 433 — Inventário · cada componente, com sua ficha\n")
	fmt.Fprintf(&b, "Projeto: %s · arquivos lidos: %s\n\n", r.Project, strings.Join(s.FilesRead, ", "))
	fmt.Fprintf(&b, "Acervo: %d componentes (%d diretos · %d transitivos · %d de origem desconhecida)\n",
		s.Total, s.Direct, s.Transitive, s.Unknown)
	fmt.Fprintf(&b, "Licença declarada: %d/%d · versão fixa: %d/%d · fichas completas: %.2f%%\n\n",
		s.WithLicense, s.Total, s.Pinned, s.Total, s.Completeness)
	for _, c := range r.Components {
		lic := c.License
		if lic == "" {
			lic = "—"
		}
		ver := c.Version
		if ver == "" {
			ver = "(sem versão)"
		}
		fmt.Fprintf(&b, "  [%s] %-28s %-14s %-6s %-12s licença %-14s %s\n",
			c.Tombo, trunc(c.Name, 28), trunc(ver, 14), c.Ecosystem, c.Origin, trunc(lic, 14), strings.Join(c.Flags, " "))
	}
	b.WriteString("\nConferência:\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  · %s\n", f)
	}
	fmt.Fprintf(&b, "\nVeredito: %s\n", r.Verdict)
	return b.String()
}

func trunc(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}
