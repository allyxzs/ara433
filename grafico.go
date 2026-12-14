package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG desenha o armário de fichário da demo: uma gaveta por
// ecossistema, com a régua de latão mostrando quantas fichas têm licença
// declarada, e o carimbo de procedência. Determinístico, byte a byte.
func GraficoSVG(r Report) string {
	s := r.Summary
	ecos := []string{"npm", "go", "pypi", "cargo"}
	labels := map[string]string{"npm": "npm", "go": "Go", "pypi": "PyPI", "cargo": "Cargo"}
	licByEco := map[string]int{}
	for _, c := range r.Components {
		if c.License != "" {
			licByEco[c.Ecosystem]++
		}
	}
	// Ecossistemas fora do quarteto (não deveria acontecer) entram no fim.
	extra := []string{}
	for eco := range s.ByEcosystem {
		found := false
		for _, e := range ecos {
			if e == eco {
				found = true
			}
		}
		if !found {
			extra = append(extra, eco)
		}
	}
	sort.Strings(extra)
	ecos = append(ecos, extra...)

	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img">` + "\n")
	b.WriteString("<title>ARA 433 Inventário — gavetas por ecossistema</title>\n")
	// Parede e armário de madeira
	b.WriteString(`<rect width="820" height="460" fill="#2e2118"/>` + "\n")
	b.WriteString(`<rect x="36" y="24" width="748" height="412" rx="6" fill="#5a3d24" stroke="#3a2716" stroke-width="4"/>` + "\n")
	b.WriteString(`<rect x="36" y="24" width="748" height="14" fill="#6d4a2c"/>` + "\n")
	// Placa de latão
	b.WriteString(`<rect x="250" y="46" width="320" height="40" rx="4" fill="#c9a24b" stroke="#8a6d2a" stroke-width="2"/>` + "\n")
	fmt.Fprintf(&b, `<text x="410" y="72" text-anchor="middle" font-family="Georgia,serif" font-size="19" letter-spacing="3" fill="#3a2c10">ARQUIVO · ARA 433</text>`+"\n")
	fmt.Fprintf(&b, `<text x="410" y="108" text-anchor="middle" font-family="Georgia,serif" font-size="15" fill="#e8d9b8">%s — %d componentes fichados · %d diretos · %d transitivos · %d de origem desconhecida</text>`+"\n",
		esc(r.Project), s.Total, s.Direct, s.Transitive, s.Unknown)

	maxN := 1
	for _, eco := range ecos {
		if s.ByEcosystem[eco] > maxN {
			maxN = s.ByEcosystem[eco]
		}
	}
	y := 128
	for _, eco := range ecos {
		n := s.ByEcosystem[eco]
		lic := licByEco[eco]
		barW := 0.0
		licW := 0.0
		if maxN > 0 {
			barW = 430 * float64(n) / float64(maxN)
		}
		if n > 0 {
			licW = barW * float64(lic) / float64(n)
		}
		// Gaveta com veios, porta-etiqueta e puxador de latão
		fmt.Fprintf(&b, `<rect x="64" y="%d" width="692" height="58" rx="4" fill="#6b472a" stroke="#402a17" stroke-width="2"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="74" y="%d" width="672" height="38" rx="3" fill="none" stroke="#7d5636" stroke-width="1"/>`+"\n", y+10)
		fmt.Fprintf(&b, `<rect x="92" y="%d" width="118" height="30" fill="#f3ead2" stroke="#8a6d2a"/>`+"\n", y+14)
		label := labels[eco]
		if label == "" {
			label = eco
		}
		fmt.Fprintf(&b, `<text x="151" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="16" fill="#3a2c18">%s · %d</text>`+"\n", y+34, esc(label), n)
		// Régua: fundo creme = fichas; trecho verde = com licença declarada
		fmt.Fprintf(&b, `<rect x="232" y="%d" width="%.1f" height="18" fill="#e5d7b4"/>`+"\n", y+20, barW)
		fmt.Fprintf(&b, `<rect x="232" y="%d" width="%.1f" height="18" fill="#4c7245"/>`+"\n", y+20, licW)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="13" fill="#f3ead2">licença %d/%d</text>`+"\n", 242+barW, y+34, lic, n)
		// Puxador
		fmt.Fprintf(&b, `<rect x="688" y="%d" width="44" height="10" rx="5" fill="#c9a24b" stroke="#8a6d2a"/>`+"\n", y+24)
		y += 70
	}
	// Rodapé: etiqueta de prateleira + carimbo
	fmt.Fprintf(&b, `<text x="64" y="424" font-family="Georgia,serif" font-size="14" fill="#e8d9b8">versão fixa %d/%d · fichas completas %.2f%% · sem licença declarada %d</text>`+"\n",
		s.Pinned, s.Total, s.Completeness, s.NoLicense)
	b.WriteString(`<g transform="rotate(-8 700 408)"><rect x="618" y="390" width="164" height="34" fill="none" stroke="#a83a2e" stroke-width="2.5" rx="3"/><text x="700" y="412" text-anchor="middle" font-family="monospace" font-size="13" letter-spacing="1" fill="#c8553f">PROCEDÊNCIA A CONFERIR</text></g>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
