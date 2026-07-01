package examples

import (
	"embed"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

const DefaultName = "service-usd"

//go:embed *.json
var files embed.FS

func Names() []string {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		names = append(names, strings.TrimSuffix(entry.Name(), ".json"))
	}
	sort.Strings(names)
	return names
}

func Read(name string) ([]byte, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = DefaultName
	}
	if strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("example name must not contain path separators")
	}
	if filepath.Ext(name) == "" {
		name += ".json"
	}
	if filepath.Ext(name) != ".json" {
		return nil, fmt.Errorf("example name must refer to a JSON file")
	}
	data, err := files.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("embedded example %q not found", strings.TrimSuffix(name, ".json"))
	}
	return data, nil
}
