package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const csvHeader = "id,isbn,title,author,year,genre,copies,available\n"

func writeFiles(t *testing.T, files map[string]string) {
	t.Helper()
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func fileNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func importTree(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	writeFiles(t, map[string]string{
		"data/import/a.csv":        csvHeader + "7,9786041000001,Go,A,2015,Tech,2,1\n8,9786041000002,\"C, căn bản\",B,1978,Tech,1,1\n",
		"data/import/kho/b.csv":    csvHeader + "1,9786041000001,Go,A,2015,Tech,3,3\n",
		"data/import/.cache/c.csv": csvHeader + "1,9786041000009,Ẩn,A,2015,Tech,1,1\n",
		"data/import/note.txt":     "ghi chú\n",
	})
}

func command(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut strings.Builder
	code = runCommand(args[0], args[1:], &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestImportMergesAndBacksUp(t *testing.T) {
	importTree(t)
	if code, out, errOut := command(t, "import", "data/import"); code != 0 || out != "đã nhập 3 sách từ 2 file\n" || errOut != "" {
		t.Fatalf("import = %d, %q, %q", code, out, errOut)
	}
	if got, want := session(t, "data", "list\n"), "1. Go [9786041000001] còn 4/5\n2. C, căn bản [9786041000002] còn 1/1\ntạm biệt\n"; got != want {
		t.Errorf("list = %q, want %q", got, want)
	}
	if got := fileNames(t, "data/backup"); !slices.Equal(got, []string{"a.csv", "b.csv"}) {
		t.Errorf("backup = %q", got)
	}
	src, _ := os.ReadFile("data/import/a.csv")
	if dst, err := os.ReadFile("data/backup/a.csv"); err != nil || string(src) != string(dst) {
		t.Errorf("backup/a.csv differs from its source (err %v)", err)
	}
}

func TestImportSkipsMalformedFile(t *testing.T) {
	importTree(t)
	writeFiles(t, map[string]string{"data/import/a.csv": csvHeader + "1,9786041000001,Go,A,abc,Tech,2,1\n"})
	code, out, errOut := command(t, "import", "data/import")
	if code != 1 || out != "đã nhập 1 sách từ 1 file\n" || !strings.Contains(errOut, "a.csv: dòng 2: cột year") {
		t.Errorf("import = %d, %q, %q", code, out, errOut)
	}
	if got := fileNames(t, "data/backup"); !slices.Equal(got, []string{"b.csv"}) {
		t.Errorf("backup = %q, want only b.csv", got)
	}
}

func TestImportIgnoresOwnCatalogAndBackups(t *testing.T) {
	importTree(t)
	command(t, "import", "data/import")
	before, _ := os.ReadFile("data/books.csv")
	for _, dir := range []string{"data/backup", "data/books.csv"} {
		if code, out, errOut := command(t, "import", dir); code != 0 || out != "đã nhập 0 sách từ 0 file\n" {
			t.Errorf("import %s = %d, %q, %q", dir, code, out, errOut)
		}
	}
	if after, _ := os.ReadFile("data/books.csv"); string(after) != string(before) {
		t.Errorf("catalog changed:\n%s\nwant:\n%s", after, before)
	}
	if data, _ := os.ReadFile("data/backup/a.csv"); len(data) == 0 {
		t.Error("backup/a.csv was truncated")
	}
}

func TestImportInSession(t *testing.T) {
	importTree(t)
	got := session(t, "data", "import data/import\nimport\nimport data/nope\nquit\n")
	if !strings.HasPrefix(got, "đã nhập 3 sách từ 2 file\ncách dùng: import <tên trong data/>\nnhập data/nope: ") {
		t.Errorf("session = %q", got)
	}
}

func TestCommandUsageErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"import"}, {"import", "a", "b"}, {"nope"}} {
		if code, out, errOut := command(t, args...); code == 0 || out != "" || !strings.Contains(errOut, "cách dùng") {
			t.Errorf("golib %q = %d, %q, %q; want usage error", args, code, out, errOut)
		}
	}
}

func TestImportStaysInsideData(t *testing.T) {
	importTree(t)
	outside := csvHeader + "1,9786041000007,Lộ,A,2015,Tech,1,1\n"
	writeFiles(t, map[string]string{"secret.csv": outside, "ngoai/x.csv": outside})
	for link, target := range map[string]string{
		"data/evil": "/etc/passwd", "data/evil-dir": "../ngoai", "data/links/leak.csv": "../../secret.csv",
	} {
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	for _, arg := range []string{"../secret.csv", "data/../../secret.csv", "/etc/passwd", "evil", "data/evil", "evil-dir", "evil-dir/x.csv", "links"} {
		code, _, errOut := command(t, "import", arg)
		if code != 1 || !strings.Contains(errOut, "path escapes from parent") {
			t.Errorf("import %s = %d, %q; want path escapes from parent", arg, code, errOut)
		}
	}
	if got := session(t, "data", "list\n"); got != "catalog rỗng\ntạm biệt\n" {
		t.Errorf("outside data reached the catalog: %q", got)
	}
}

func TestImportAcceptsNamesRelativeToData(t *testing.T) {
	for arg, want := range map[string]string{
		"import":                "đã nhập 3 sách từ 2 file\n",
		"data/import/":          "đã nhập 3 sách từ 2 file\n",
		"data":                  "đã nhập 3 sách từ 2 file\n",
		"import/kho/b.csv":      "đã nhập 1 sách từ 1 file\n",
		"./data/import/a.csv":   "đã nhập 2 sách từ 1 file\n",
		"import/.cache/../kho/": "đã nhập 1 sách từ 1 file\n",
	} {
		importTree(t)
		if code, out, errOut := command(t, "import", arg); code != 0 || out != want {
			t.Errorf("import %s = %d, %q, %q; want %q", arg, code, out, errOut, want)
		}
	}
}
