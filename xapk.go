package apkget

import (
	"archive/zip"
	"fmt"
	"path/filepath"
	"strings"
)

func validateXAPK(bundlePath string) error {
	archive, err := zip.OpenReader(bundlePath)
	if err != nil {
		return fmt.Errorf("not a ZIP/XAPK archive: %w", err)
	}
	defer func() { _ = archive.Close() }()

	for _, file := range archive.File {
		name := strings.ToLower(filepath.ToSlash(file.Name))
		if !file.FileInfo().IsDir() && strings.HasSuffix(name, ".apk") {
			return nil
		}
	}
	return fmt.Errorf("archive contains no nested APK files")
}

// detectAndroidArchiveType reports "xapk" for a bundle that contains nested
// APK files and "apk" for a single APK (AndroidManifest.xml at the root).
func detectAndroidArchiveType(path string) (string, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return "", fmt.Errorf("not a ZIP archive: %w", err)
	}
	defer func() { _ = archive.Close() }()

	hasManifest := false
	for _, file := range archive.File {
		if file.FileInfo().IsDir() {
			continue
		}
		name := strings.ToLower(filepath.ToSlash(file.Name))
		if strings.HasSuffix(name, ".apk") {
			return "xapk", nil
		}
		if name == "androidmanifest.xml" {
			hasManifest = true
		}
	}
	if hasManifest {
		return "apk", nil
	}
	return "", fmt.Errorf("archive has neither nested APK files nor a root AndroidManifest.xml")
}
