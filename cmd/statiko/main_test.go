package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0666); err != nil {
		t.Fatal(err)
	}
}

// Heading IDs must be unique within a page, but must not depend on the headings
// of any other page on the site.
func TestHeadingIDsPerPage(t *testing.T) {
	root := t.TempDir()
	conf := siteConfig{
		SourcePath:       filepath.Join(root, "pages-md"),
		DestinationPath:  filepath.Join(root, "html"),
		PageTemplateFile: filepath.Join(root, "template.html"),
		PostPattern:      `[0-9]{8}-.*`,
	}
	writeTestFile(t, conf.PageTemplateFile, "{{ .Body }}")

	page := "# Title\n\n## Intro\n\n[link](#intro)\n\n## Intro\n"
	names := []string{"a", "b", "c"}
	for _, name := range names {
		writeTestFile(t, filepath.Join(conf.SourcePath, name+".md"), page)
	}

	if err := renderPages(conf); err != nil {
		t.Fatal(err)
	}

	for _, name := range names {
		output, err := os.ReadFile(filepath.Join(conf.DestinationPath, name+".html"))
		if err != nil {
			t.Fatal(err)
		}
		for _, heading := range []string{
			`<h1 id="title">`,
			`<h2 id="intro">`,
			`<h2 id="intro-1">`,
		} {
			if !strings.Contains(string(output), heading) {
				t.Errorf("%s.html: missing %s in output:\n%s", name, heading, output)
			}
		}
	}
}
