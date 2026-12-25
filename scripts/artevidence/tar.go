package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func shouldExcludeTar(rel string) bool {
	return shouldExcludeTarForVersion(rel, "0.1.6")
}

func shouldExcludeTarForVersion(rel, version string) bool {
	rel = filepath.ToSlash(strings.TrimPrefix(rel, "./"))
	if strings.HasSuffix(rel, ".tmp") {
		return true
	}
	// Only the 0.1.5/0.1.6 legacy motion groups (clear/orbit/clock) are
	// excluded; 0.1.7+ groups such as 0.1.8's own orbit must stay in the
	// self-contained review archive.
	if version == "0.1.5" || version == "0.1.6" {
		if strings.HasPrefix(rel, "motion-shadow/clear/") ||
			strings.HasPrefix(rel, "motion-shadow/orbit/") ||
			strings.HasPrefix(rel, "motion-shadow/clock/") {
			return strings.HasSuffix(rel, ".png")
		}
	}
	return false
}

func writeTarSection(outDir, version string) (string, error) {
	parent := filepath.Dir(outDir)
	base := filepath.Base(outDir)
	tarPath := filepath.Join(parent, base+".tar.gz")
	// Log the exclusion rule before walking so the log itself is included.
	exclLog := filepath.Join(outDir, "logs", "tar-exclusions.log")
	_ = os.MkdirAll(filepath.Dir(exclLog), 0o755)
	exclText := "Archive includes all motion frames, mp4, contact sheets and per-frame logs.\n"
	if version == "0.1.5" || version == "0.1.6" {
		exclText = "Archive excludes large motion full-frame PNGs under motion-shadow/{clear,orbit,clock}/*.png.\nFrames remain in the local evidence directory; mp4, contact sheets and per-frame logs are included.\n"
	}
	_ = os.WriteFile(exclLog, []byte(exclText), 0o644)
	tmpPath := tarPath + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return "", err
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	walkErr := filepath.Walk(outDir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(outDir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if shouldExcludeTarForVersion(rel, version) {
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = base + "/" + rel
		if info.IsDir() {
			hdr.Name += "/"
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, in)
		_ = in.Close()
		return copyErr
	})
	closeErr := tw.Close()
	gzErr := gz.Close()
	fErr := f.Close()
	if walkErr != nil {
		_ = os.Remove(tmpPath)
		return "", walkErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return "", closeErr
	}
	if gzErr != nil {
		_ = os.Remove(tmpPath)
		return "", gzErr
	}
	if fErr != nil {
		_ = os.Remove(tmpPath)
		return "", fErr
	}
	if err := os.Rename(tmpPath, tarPath); err != nil {
		return "", err
	}
	if version == "0.1.5" || version == "0.1.6" {
		fmt.Fprintf(os.Stderr, "[tar] wrote %s (excluded motion full-frame PNGs)\n", tarPath)
	} else {
		fmt.Fprintf(os.Stderr, "[tar] wrote %s (all motion frames included)\n", tarPath)
	}
	return tarPath, nil
}
