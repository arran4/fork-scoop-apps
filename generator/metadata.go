// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

const kind = "Scoop"

func bucketName(s Site) string {
	return path.Base(s.Repository)
}

func setup(s Site) string {
	return "scoop bucket add " + quotePS(bucketName(s)) + " " + quotePS(s.Clone)
}

func load(root, _ fs.FS, s Site) ([]Package, error) {
	dir := "bucket"
	entries, err := fs.ReadDir(root, dir)
	if errors.Is(err, fs.ErrNotExist) {
		dir = "."
		entries, err = fs.ReadDir(root, dir)
	}
	if err != nil {
		return nil, err
	}
	var out []Package
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.EqualFold(path.Ext(entry.Name()), ".json") {
			continue
		}
		recipe := path.Join(dir, entry.Name())
		b, err := fs.ReadFile(root, recipe)
		if err != nil {
			return nil, err
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, fmt.Errorf("%s: %w", recipe, err)
		}
		str := func(key string) string {
			var v string
			_ = json.Unmarshal(m[key], &v)
			return v
		}
		if dir == "." && str("version") == "" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), path.Ext(entry.Name()))
		p := Package{Name: name, Version: str("version"), Description: str("description"), Homepage: str("homepage"), Recipe: recipe, Directory: dir}
		qualified := bucketName(s) + "/" + name
		p.Install = setup(s) + "\nscoop install " + quotePS(qualified)
		p.Update = "scoop update\nscoop update " + quotePS(name)
		p.Remove = "scoop uninstall " + quotePS(name)
		for _, key := range []string{"license", "url", "hash", "architecture", "bin", "shortcuts", "depends", "suggest", "extract_dir", "extract_to", "persist", "notes", "checkver", "autoupdate"} {
			if value, ok := m[key]; ok {
				var v string
				if json.Unmarshal(value, &v) != nil {
					v = string(value)
				}
				add(&p, key, v)
			}
		}
		for _, key := range []string{"url", "architecture"} {
			var urls []string
			if key == "url" {
				var single string
				if json.Unmarshal(m[key], &single) == nil {
					urls = append(urls, single)
				} else {
					_ = json.Unmarshal(m[key], &urls)
				}
			} else {
				var arches map[string]struct {
					URL json.RawMessage
				}
				if json.Unmarshal(m[key], &arches) == nil {
					for _, a := range []string{"64bit", "32bit", "arm64"} {
						var single string
						if json.Unmarshal(arches[a].URL, &single) == nil {
							urls = append(urls, single)
						} else {
							var list []string
							_ = json.Unmarshal(arches[a].URL, &list)
							urls = append(urls, list...)
						}
					}
				}
			}
			for _, u := range urls {
				if p.Source == "" {
					p.Source = upstream(u)
				}
			}
		}
		out = append(out, p)
	}
	return out, nil
}
