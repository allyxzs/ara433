// ARA 433 — Inventário: SBOM local a partir de manifestos/lockfiles.
// Família 4xx: ferramenta de dev local e privada, sem rede.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const usage = `ARA 433 — Inventário · cada componente, com sua ficha

Uso:
  ara433 demo                  inventário da coleção-exemplo embutida
  ara433 demo --json           idem, em JSON (relatório)
  ara433 demo --sbom           idem, como documento SBOM (JSON)
  ara433 scan <pasta>          inventaria manifestos/lockfiles locais da pasta
  ara433 scan <pasta> --json   idem, em JSON (relatório)
  ara433 scan <pasta> --sbom   idem, como documento SBOM (JSON)
  ara433 serve                 arquivo de museu em http://127.0.0.1:4330
  ara433 grafico [caminho]     gera o SVG das gavetas (padrão: assets/grafico.svg)
  ara433 help                  esta ajuda

Subconjunto lido (somente leitura): package.json, package-lock.json,
go.mod, requirements.txt e Cargo.lock — na pasta e em subpastas rasas,
fora de node_modules/vendor/.git.

Privacidade: tudo roda nesta máquina. Nenhum registro é consultado,
nenhuma rede é acessada e nada é escrito na pasta inventariada.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	case "demo":
		return printReport(DemoReport(), args[1:])
	case "scan":
		rest := withoutFlags(args[1:])
		if len(rest) != 1 {
			return fmt.Errorf("uso: ara433 scan <pasta> [--json|--sbom]")
		}
		report, err := ScanDir(rest[0])
		if err != nil {
			return err
		}
		return printReport(report, args[1:])
	case "serve":
		return Serve()
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if dir := filepath.Dir(path); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(path, []byte(GraficoSVG(DemoReport())), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", path)
		return nil
	default:
		fmt.Print(usage)
		return fmt.Errorf("comando desconhecido: %s", args[0])
	}
}

func printReport(r Report, flags []string) error {
	switch {
	case hasFlag(flags, "--sbom"):
		return printJSON(BuildSBOM(r))
	case hasFlag(flags, "--json"):
		return printJSON(r)
	default:
		fmt.Print(FormatReport(r))
		return nil
	}
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func withoutFlags(args []string) []string {
	var out []string
	for _, a := range args {
		if len(a) < 2 || a[:2] != "--" {
			out = append(out, a)
		}
	}
	return out
}
