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
