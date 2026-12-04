package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCleanModesUseSameFileRules(t *testing.T) {
	tests := []struct {
		name          string
		recursive     bool
		includeHidden bool
		force         bool
		wantCount     int
	}{
		{name: "current directory", wantCount: 2},
		{name: "recursive", recursive: true, wantCount: 3},
		{name: "recursive including hidden", recursive: true, includeHidden: true, wantCount: 4},
		{name: "force without source", force: true, wantCount: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			oldDir, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chdir(dir); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := os.Chdir(oldDir); err != nil {
					t.Error(err)
				}
			}()

			for path, content := range map[string]string{
				"doc.tex":             "",
				"doc.aux":             "",
				"refs.bib":            "",
				"refs.bbl":            "",
				"orphan.aux":          "",
				"notes.txt":           "",
				"nested/chapter.tex":  "",
				"nested/chapter.aux":  "",
				".hidden/chapter.tex": "",
				".hidden/chapter.aux": "",
			} {
				fullPath := filepath.Join(dir, path)
				if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(fullPath, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}

			oldDryrun, oldRecycle := *dryrun, *recycle
			oldIncludeHidden, oldForce := *includeHidden, *force
			*dryrun = false
			*recycle = false
			*includeHidden = tt.includeHidden
			*force = tt.force
			defer func() {
				*dryrun, *recycle = oldDryrun, oldRecycle
				*includeHidden, *force = oldIncludeHidden, oldForce
			}()

			var count int
			if tt.recursive {
				count = recursiveClean()
			} else {
				count = nonRecursiveClean()
			}
			if count != tt.wantCount {
				t.Fatalf("clean count = %d, want %d", count, tt.wantCount)
			}

			for path, wantExists := range map[string]bool{
				"doc.aux":             false,
				"refs.bbl":            false,
				"orphan.aux":          !tt.force,
				"notes.txt":           true,
				"nested/chapter.aux":  !tt.recursive,
				".hidden/chapter.aux": !tt.recursive || !tt.includeHidden,
			} {
				_, err := os.Stat(filepath.Join(dir, path))
				if gotExists := err == nil; gotExists != wantExists {
					t.Errorf("%s exists = %t, want %t (error: %v)", path, gotExists, wantExists, err)
				}
			}
		})
	}
}

func TestMatchingTempFileReturnsFirstMatchingSuffix(t *testing.T) {
	got, matched := matchingTempFile("document.synctex.gz.sum.synctex")
	if !matched {
		t.Fatal("expected a temporary extension match")
	}
	if want := ".synctex"; got.extension != want {
		t.Fatalf("matching extension = %q, want %q", got.extension, want)
	}
}

func TestAdditionalExtensionsRequireTexSource(t *testing.T) {
	extensions := []string{
		".adx", ".alg", ".and", ".bmt", ".cut", ".end", ".ent", ".fff",
		".figlist", ".glo", ".glsdefs", ".glstex", ".ist", ".ldx", ".lnd",
		".loa", ".lol", ".lom", ".maf", ".mw", ".mx", ".nlg", ".nlo", ".nls",
		".pdfa.xmpi", ".pdfsync", ".plf", ".plt", ".ptc", ".pre", ".pytxcode",
		".pyg", ".pygtex", ".rdx", ".rnd", ".sage", ".sage.py", ".sdx", ".snd",
		".sbl", ".slg", ".slo", ".sls", ".sym", ".thm", ".tua", ".tub", ".tuc",
		".ttt", ".upa", ".upb", ".xcp", ".xmpi",
	}

	oldDryrun, oldRecycle, oldForce := *dryrun, *recycle, *force
	*dryrun, *recycle, *force = false, false, false
	defer func() {
		*dryrun, *recycle, *force = oldDryrun, oldRecycle, oldForce
	}()

	dir := t.TempDir()
	source := filepath.Join(dir, "document.tex")
	if err := os.WriteFile(source, nil, 0600); err != nil {
		t.Fatal(err)
	}

	for _, extension := range extensions {
		path := filepath.Join(dir, "document"+extension)
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		if !cleanFile(path) {
			t.Errorf("cleanFile(%q) = false, want true", path)
			continue
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%q still exists or stat failed unexpectedly: %v", path, err)
		}
	}

	orphan := filepath.Join(dir, "orphan.nlo")
	if err := os.WriteFile(orphan, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if cleanFile(orphan) {
		t.Errorf("cleanFile(%q) = true without matching source, want false", orphan)
	}

	for _, path := range []string{
		filepath.Join(dir, "references.bib.bak"),
		filepath.Join(dir, "references.bib.sav"),
		filepath.Join(dir, "document.auxlock"),
		filepath.Join(dir, "document.synctex.gz(busy)"),
		filepath.Join(dir, "document.dvi"),
		filepath.Join(dir, "document.pdf_tex"),
	} {
		if _, matched := matchingTempFile(path); matched {
			t.Errorf("matchingTempFile(%q) unexpectedly matched a backup", path)
		}
	}
}
