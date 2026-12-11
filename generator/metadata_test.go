// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestScoop(t *testing.T) {
	root := fstest.MapFS{"bucket/example.json": {Data: []byte(`{"version":"1.2","description":"<script>alert(1)</script>","license":{"identifier":"MIT"},"architecture":{"64bit":{"url":"https://github.com/example/tool/releases/download/v1/tool.zip","hash":"abc"}},"bin":["tool.exe"]}`)}}
	files, err := generate(root, fstest.MapFS{}, templates, testSite())
	if err != nil {
		t.Fatal(err)
	}
	page := string(files["packages/example/1.2/index.html"])
	for _, want := range []string{"scoop bucket add", "packages/example", "abc", "tool.exe", "https://github.com/example/tool"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(page, "<script>alert(1)</script>") {
		t.Fatal("unsafe HTML")
	}
}

func TestMalformed(t *testing.T) {
	root := fstest.MapFS{"bucket/broken.json": {Data: []byte("{")}}
	if _, err := generate(root, fstest.MapFS{}, templates, testSite()); err == nil {
		t.Fatal("invalid manifest accepted")
	}
}
