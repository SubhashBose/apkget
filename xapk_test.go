package apkget

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func writeZip(t *testing.T, names ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "artifact.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for _, name := range names {
		entry, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = entry.Write([]byte("x"))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDetectAndroidArchiveType(t *testing.T) {
	cases := []struct {
		name    string
		entries []string
		want    string
	}{
		{"single APK", []string{"AndroidManifest.xml", "classes.dex", "res/layout/main.xml"}, "apk"},
		{"XAPK bundle", []string{"manifest.json", "com.example.apk", "config.arm64_v8a.apk"}, "xapk"},
		{"APKS bundle", []string{"splits/base-master.apk"}, "xapk"},
	}
	for _, tc := range cases {
		got, err := detectAndroidArchiveType(writeZip(t, tc.entries...))
		if err != nil || got != tc.want {
			t.Errorf("%s: detectAndroidArchiveType() = %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
	if _, err := detectAndroidArchiveType(writeZip(t, "readme.txt")); err == nil {
		t.Error("zip without manifest or nested APKs: want error")
	}
	notZip := filepath.Join(t.TempDir(), "page.html")
	_ = os.WriteFile(notZip, []byte("<html>blocked</html>"), 0o644)
	if _, err := detectAndroidArchiveType(notZip); err == nil {
		t.Error("non-zip file: want error")
	}
}
