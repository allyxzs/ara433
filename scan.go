package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Manifestos do subconjunto documentado, procurados na pasta indicada e
// em subpastas rasas (profundidade ≤ 3), fora de node_modules/vendor/.git.
var manifestNames = map[string]bool{
	"package.json": true, "package-lock.json": true, "go.mod": true,
	"requirements.txt": true, "Cargo.lock": true,
}

const maxManifestBytes = 8 << 20 // 8 MiB por arquivo; acima disso, erro claro

// ScanDir inventaria uma pasta local. Somente leitura, sem rede.
func ScanDir(root string) (Report, error) {
	info, err := os.Stat(root)
	if err != nil {
		return Report{}, fmt.Errorf("pasta não encontrada: %s", root)
	}
	if !info.IsDir() {
		return Report{}, fmt.Errorf("não é uma pasta: %s", root)
	}
	var found []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // subpasta ilegível não derruba o inventário
		}
		rel, _ := filepath.Rel(root, path)
		depth := 0
		if rel != "." {
			depth = strings.Count(rel, string(filepath.Separator)) + 1
		}
		if d.IsDir() {
			name := d.Name()
			if rel != "." && (name == "node_modules" || name == "vendor" || name == ".git" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			if depth > 3 {
				return filepath.SkipDir
			}
			return nil
		}
		if depth <= 3 && manifestNames[d.Name()] {
			found = append(found, path)
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	if len(found) == 0 {
		return Report{}, fmt.Errorf("nenhum manifesto do subconjunto (package.json, package-lock.json, go.mod, requirements.txt, Cargo.lock) em %s", root)
	}
	sort.Strings(found)
	files := map[string][]byte{}
	var names []string
	for _, path := range found {
		data, err := readCapped(path)
		if err != nil {
			return Report{}, err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		files[rel] = data
		names = append(names, rel)
	}
	project := filepath.Base(filepath.Clean(root))
	if abs, err := filepath.Abs(root); err == nil && project == "." {
		project = filepath.Base(abs)
	}
	return InventoryFromFiles(project, files, names)
}

func readCapped(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if st.Size() > maxManifestBytes {
		return nil, fmt.Errorf("%s tem %d bytes (limite de %d por manifesto)", path, st.Size(), maxManifestBytes)
	}
	buf := make([]byte, st.Size())
	_, err = f.Read(buf)
	if err != nil && st.Size() > 0 {
		// Read pode devolver menos; completa com ReadAt.
		if _, err2 := f.ReadAt(buf, 0); err2 != nil {
			return nil, err2
		}
	}
	return buf, nil
}

// InventoryFromFiles é o coração compartilhado por scan e demo: recebe o
// conteúdo dos manifestos (nome relativo → bytes) e monta o relatório.
// package.json é lido antes do lock para separar direto de transitivo.
func InventoryFromFiles(project string, files map[string][]byte, names []string) (Report, error) {
	sorted := append([]string{}, names...)
	sort.Strings(sorted)
	var comps []Component
	directNPM := map[string]bool{}
	hasPackageJSON := false
	// 1ª passada: package.json (define diretos npm e talvez o nome).
	for _, name := range sorted {
		if filepath.Base(name) != "package.json" {
			continue
		}
		hasPackageJSON = true
		proj, cs, err := ParsePackageJSON(files[name], name)
		if err != nil {
			return Report{}, err
		}
		if proj != "" && project == "" {
			project = proj
		}
		for _, c := range cs {
			directNPM[c.Name] = true
		}
		comps = append(comps, cs...)
	}
	// 2ª passada: o restante.
	for _, name := range sorted {
		switch filepath.Base(name) {
		case "package.json":
			// já lido
		case "package-lock.json":
			var direct map[string]bool
			if hasPackageJSON {
				direct = directNPM
			}
			_, cs, err := ParsePackageLock(files[name], name, direct)
			if err != nil {
				return Report{}, err
			}
			comps = append(comps, cs...)
		case "go.mod":
			mod, cs, err := ParseGoMod(files[name], name)
			if err != nil {
				return Report{}, err
			}
			if mod != "" && project == "" {
				project = mod
			}
			comps = append(comps, cs...)
		case "requirements.txt":
			cs, err := ParseRequirements(files[name], name)
			if err != nil {
				return Report{}, err
			}
			comps = append(comps, cs...)
		case "Cargo.lock":
			cs, err := ParseCargoLock(files[name], name)
			if err != nil {
				return Report{}, err
			}
			comps = append(comps, cs...)
		}
	}
	if len(comps) == 0 {
		return Report{}, fmt.Errorf("manifestos encontrados (%s), mas nenhum componente declarado", strings.Join(sorted, ", "))
	}
	if project == "" {
		project = "projeto"
	}
	return Analyze(project, comps, sorted), nil
}
