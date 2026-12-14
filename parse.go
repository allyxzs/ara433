package main

// Parsers do subconjunto documentado (só leitura local, sem rede):
//   - package.json      dependencies/devDependencies/peer/optional + license do projeto
//   - package-lock.json "packages" (lockfile v2/v3) e "dependencies" legado (v1)
//   - go.mod            require (bloco ou linha), "// indirect" = transitivo
//   - requirements.txt  nome[extras] especificação ; comentários e opções ignorados
//   - Cargo.lock        [[package]] name/version/dependencies
// Licença só aparece onde o próprio arquivo a declara (npm). go.mod,
// requirements.txt e Cargo.lock não declaram licença: a ficha fica
// "sem-licenca" — ausência no arquivo, não veredito sobre o componente.

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// IsPinnedSpec diz se uma especificação de versão é exata (fixa).
// "^1.2.3", "~1.2", ">=3.0", "*", "latest", "1.x", "==1.*" não são fixas.
func IsPinnedSpec(spec string) bool {
	s := strings.TrimSpace(spec)
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "==") {
		s = strings.TrimSpace(s[2:])
	} else if strings.HasPrefix(s, "=") {
		s = strings.TrimSpace(s[1:])
	}
	if strings.ContainsAny(s, "^~><|*xX ") || strings.Contains(s, "||") {
		return false
	}
	if s == "latest" || strings.Contains(s, "://") || strings.HasPrefix(s, "git") || strings.HasPrefix(s, "file:") {
		return false
	}
	// Precisa parecer versão: começa com dígito ou v+dígito.
	t := strings.TrimPrefix(s, "v")
	return len(t) > 0 && t[0] >= '0' && t[0] <= '9'
}

// --- package.json ---

type packageJSON struct {
	Name                 string            `json:"name"`
	Version              string            `json:"version"`
	License              json.RawMessage   `json:"license"`
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
}

func licenseString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var obj struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return strings.TrimSpace(obj.Type)
	}
	return ""
}

// ParsePackageJSON devolve (nome do projeto, componentes diretos).
func ParsePackageJSON(data []byte, source string) (string, []Component, error) {
	var pj packageJSON
	if err := json.Unmarshal(data, &pj); err != nil {
		return "", nil, fmt.Errorf("%s: JSON inválido: %w", source, err)
	}
	seen := map[string]bool{}
	var out []Component
	for _, deps := range []map[string]string{pj.Dependencies, pj.DevDependencies, pj.OptionalDependencies, pj.PeerDependencies} {
		names := sortedKeys(deps)
		for _, name := range names {
			if seen[name] {
				continue
			}
			seen[name] = true
			spec := deps[name]
			out = append(out, Component{
				Name: name, Version: spec, Ecosystem: "npm",
				Origin: "direto", Pinned: IsPinnedSpec(spec), Source: source,
			})
		}
	}
	return pj.Name, out, nil
}

// --- package-lock.json ---

type lockEntry struct {
	Version string          `json:"version"`
	License json.RawMessage `json:"license"`
	Dev     bool            `json:"dev"`
}

type packageLock struct {
	Name         string               `json:"name"`
	Packages     map[string]lockEntry `json:"packages"`
	Dependencies map[string]lockEntry `json:"dependencies"`
}

// ParsePackageLock inventaria o lock. directNames (do package.json, se
// houver) separa direto de transitivo; sem ele, a origem fica desconhecida.
func ParsePackageLock(data []byte, source string, directNames map[string]bool) (string, []Component, error) {
	var lk packageLock
	if err := json.Unmarshal(data, &lk); err != nil {
		return "", nil, fmt.Errorf("%s: JSON inválido: %w", source, err)
	}
	var out []Component
	if len(lk.Packages) > 0 {
		for _, path := range sortedKeys(lk.Packages) {
			if path == "" {
				continue // a raiz é o próprio projeto
			}
			name := path
			if i := strings.LastIndex(path, "node_modules/"); i >= 0 {
				name = path[i+len("node_modules/"):]
			}
			e := lk.Packages[path]
			out = append(out, lockComponent(name, e, source, directNames))
		}
		return lk.Name, out, nil
	}
	for _, name := range sortedKeys(lk.Dependencies) {
		out = append(out, lockComponent(name, lk.Dependencies[name], source, directNames))
	}
	return lk.Name, out, nil
}

func lockComponent(name string, e lockEntry, source string, directNames map[string]bool) Component {
	origin := "desconhecido"
	if directNames != nil {
		if directNames[name] {
			origin = "direto"
		} else {
			origin = "transitivo"
		}
	}
	return Component{
		Name: name, Version: e.Version, Ecosystem: "npm",
		License: licenseString(e.License), Origin: origin,
		Pinned: e.Version != "", Source: source,
	}
}

// --- go.mod ---

// ParseGoMod devolve (módulo, componentes). "// indirect" = transitivo.
func ParseGoMod(data []byte, source string) (string, []Component, error) {
	module := ""
	var out []Component
	inBlock := false
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		indirect := strings.Contains(line, "// indirect")
		if i := strings.Index(line, "//"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		switch {
		case strings.HasPrefix(line, "module "):
			module = strings.TrimSpace(strings.TrimPrefix(line, "module "))
		case line == "require (":
			inBlock = true
		case inBlock && line == ")":
			inBlock = false
		case strings.HasPrefix(line, "require "):
			if c, ok := goRequire(strings.TrimSpace(strings.TrimPrefix(line, "require ")), indirect, source); ok {
				out = append(out, c)
			}
		case inBlock && line != "":
			if c, ok := goRequire(line, indirect, source); ok {
				out = append(out, c)
			}
		}
	}
	return module, out, nil
}

func goRequire(s string, indirect bool, source string) (Component, bool) {
	f := strings.Fields(s)
	if len(f) < 2 {
		return Component{}, false
	}
	origin := "direto"
	if indirect {
		origin = "transitivo"
	}
	return Component{
		Name: f[0], Version: f[1], Ecosystem: "go", Origin: origin,
		Pinned: IsPinnedSpec(f[1]), Source: source,
	}, true
}

// --- requirements.txt ---

var reqNameRe = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*)(\[[^\]]*\])?\s*(.*)$`)

// ParseRequirements: cada linha é uma dependência direta declarada.
// Opções (-r, -e, --hash…), comentários e linhas vazias são ignorados;
// continuações com "\" são unidas. URL direta (nome @ url) entra sem
// versão fixa.
func ParseRequirements(data []byte, source string) ([]Component, error) {
	text := strings.ReplaceAll(string(data), "\\\n", " ")
	var out []Component
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if i := strings.Index(line, " #"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}
		m := reqNameRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		spec := strings.TrimSpace(m[3])
		// Remove marcadores de ambiente e hashes: "==1.0; python_version<'3'"
		if i := strings.Index(spec, ";"); i >= 0 {
			spec = strings.TrimSpace(spec[:i])
		}
		if i := strings.Index(spec, "--hash"); i >= 0 {
			spec = strings.TrimSpace(spec[:i])
		}
		version := spec
		pinned := false
		if strings.HasPrefix(spec, "==") && !strings.Contains(spec, ",") {
			version = strings.TrimSpace(spec[2:])
			pinned = IsPinnedSpec(spec)
		} else if strings.HasPrefix(spec, "@") {
			version = strings.TrimSpace(spec[1:])
		}
		out = append(out, Component{
			Name: m[1], Version: version, Ecosystem: "pypi",
			Origin: "direto", Pinned: pinned, Source: source,
		})
	}
	return out, nil
}

// --- Cargo.lock ---

// ParseCargoLock: [[package]] name/version. O lock sozinho não diz quem é
// direto (isso mora no Cargo.toml, fora do subconjunto), então a origem
// fica "desconhecido" — documentado, não chutado.
func ParseCargoLock(data []byte, source string) ([]Component, error) {
	var out []Component
	var cur *Component
	flush := func() {
		if cur != nil && cur.Name != "" {
			out = append(out, *cur)
		}
		cur = nil
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "[[package]]":
			flush()
			cur = &Component{Ecosystem: "cargo", Origin: "desconhecido", Source: source}
		case cur != nil && strings.HasPrefix(line, "name = "):
			cur.Name = tomlString(line)
		case cur != nil && strings.HasPrefix(line, "version = "):
			cur.Version = tomlString(line)
			cur.Pinned = cur.Version != ""
		}
	}
	flush()
	return out, nil
}

func tomlString(line string) string {
	i := strings.Index(line, "\"")
	j := strings.LastIndex(line, "\"")
	if i < 0 || j <= i {
		return ""
	}
	return line[i+1 : j]
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
