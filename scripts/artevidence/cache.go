package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type Cache struct {
	Dir    string
	Meta   map[string]string
	Hits   int
	Misses int
}

type cacheFile struct {
	Rel  string `json:"rel"`
	Kind string `json:"kind"` // png|log
}

type cacheMeta struct {
	Key   string      `json:"key"`
	Out   string      `json:"out"`
	Files []cacheFile `json:"files"`
}

func newCache(dir string) *Cache {
	return &Cache{Dir: dir, Meta: map[string]string{}}
}

func sha256Bytes(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func platformFingerprint() string {
	parts := []string{"GOOS=" + goEnv("GOOS"), "GOARCH=" + goEnv("GOARCH"), "GOVERSION=" + goEnv("GOVERSION")}
	cmd := exec.Command("go", "version")
	if out, err := cmd.Output(); err == nil {
		parts = append(parts, "go="+strings.TrimSpace(string(out)))
	}
	if out, err := exec.Command("sw_vers", "-productVersion").Output(); err == nil {
		parts = append(parts, "macos="+strings.TrimSpace(string(out)))
	}
	if out, err := exec.Command("sw_vers", "-buildVersion").Output(); err == nil {
		parts = append(parts, "build="+strings.TrimSpace(string(out)))
	}
	// Display summary: resolution/retina scale differences must not share cache.
	if out, err := exec.Command("system_profiler", "SPDisplaysDataType").Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			l := strings.TrimSpace(line)
			if strings.Contains(l, "Resolution:") || strings.Contains(l, "Retina:") || strings.Contains(l, "UI Looks like:") || strings.Contains(l, "Display Type:") {
				parts = append(parts, "display="+l)
			}
		}
	}
	return strings.Join(parts, "\n")
}

func goEnv(k string) string {
	cmd := exec.Command("go", "env", k)
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}

func gitOut(repo string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func candidateFingerprint(repo string) (string, error) {
	head, err := gitOut(repo, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	h := sha256.New()
	fmt.Fprintf(h, "HEAD=%s\n", strings.TrimSpace(head))
	diff, err := gitOut(repo, "diff", "HEAD", "--", "internal", "go.mod", "go.sum")
	if err != nil {
		return "", err
	}
	h.Write([]byte("diff="))
	h.Write([]byte(diff))
	// Untracked files under internal/ are part of the candidate's behavior too.
	untracked, err := gitOut(repo, "ls-files", "--others", "--exclude-standard", "--", "internal/")
	if err != nil {
		return "", err
	}
	paths := strings.Split(strings.TrimSpace(untracked), "\n")
	sort.Strings(paths)
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(p)))
		if err != nil {
			continue
		}
		fmt.Fprintf(h, "untracked=%s:%s\n", p, sha256Bytes(b))
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func baselineFingerprint(repo, baseRef string, patch []byte) (string, error) {
	tree, err := gitOut(repo, "rev-parse", baseRef+"^{tree}")
	if err != nil {
		return "", err
	}
	return sha256Bytes([]byte("tree=" + strings.TrimSpace(tree) + "\npatch=" + sha256Bytes(patch))), nil
}

func normalizeEnvForCache(job Job) map[string]string {
	out := map[string]string{}
	for k, v := range job.Env {
		if !strings.HasPrefix(k, "VALLEYHAVEN_") {
			continue
		}
		switch k {
		case "VALLEYHAVEN_SHOT", "VALLEYHAVEN_MOTION_DIR":
			// Output paths are already represented by Outputs/LogRel.
			rel := filepath.Base(v)
			if k == "VALLEYHAVEN_MOTION_DIR" {
				rel = "motion-shadow"
			}
			out[k] = "<OUT>/" + rel
		default:
			out[k] = v
		}
	}
	return out
}

func jobCacheKey(job Job, platformFP, sideFP string) string {
	env := normalizeEnvForCache(job)
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	fmt.Fprintf(h, "platform=%s\nside=%s\ntest=%s\nvalidate_kind=%s\n", platformFP, sideFP, job.TestName, job.Validate.Kind)
	for _, k := range keys {
		fmt.Fprintf(h, "env %s=%s\n", k, env[k])
	}
	outs := append([]string(nil), job.Outputs...)
	sort.Strings(outs)
	fmt.Fprintf(h, "log=%s\n", job.LogRel)
	for _, o := range outs {
		fmt.Fprintf(h, "out=%s\n", o)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (c *Cache) entryDir(key string) string {
	return filepath.Join(c.Dir, "jobs", key)
}

// get copies a cached job's files into outDir, rewriting absolute output path
// references in restored logs. It returns true on a valid hit.
func (c *Cache) get(key, outDir string, job Job) (bool, error) {
	if c == nil || c.Dir == "" {
		return false, nil
	}
	metaPath := filepath.Join(c.entryDir(key), "meta.json")
	b, err := os.ReadFile(metaPath)
	if err != nil {
		c.Misses++
		return false, nil
	}
	var meta cacheMeta
	if err := json.Unmarshal(b, &meta); err != nil {
		c.Misses++
		return false, nil
	}
	// Look for the job's canonical outputs and log inside the cache entry.
	files := []cacheFile{}
	for _, o := range job.Outputs {
		files = append(files, cacheFile{Rel: o, Kind: kindForRel(o)})
	}
	if job.LogRel != "" {
		files = append(files, cacheFile{Rel: job.LogRel, Kind: "log"})
	}
	tmp := map[string]string{}
	for _, f := range files {
		src := filepath.Join(c.entryDir(key), "files", filepath.FromSlash(f.Rel))
		dst := filepath.Join(outDir, filepath.FromSlash(f.Rel))
		data, err := os.ReadFile(src)
		if err != nil {
			c.Misses++
			return false, nil
		}
		if f.Kind == "log" && meta.Out != "" && meta.Out != outDir {
			data = []byte(strings.ReplaceAll(string(data), meta.Out, outDir))
		}
		tmp[dst] = string(data)
	}
	for dst, content := range tmp {
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return false, err
		}
		if err := os.WriteFile(dst, []byte(content), 0o644); err != nil {
			return false, err
		}
	}
	// Validate restored outputs and logs before declaring a hit.
	if err := validateJobOutputs(job.Validate, outDir, job.Outputs, job.LogRel); err != nil {
		c.Misses++
		return false, nil
	}
	c.Hits++
	return true, nil
}

func kindForRel(rel string) string {
	if strings.HasSuffix(rel, ".png") {
		return "png"
	}
	return "other"
}

func (c *Cache) put(key, outDir string, job Job) error {
	if c == nil || c.Dir == "" {
		return nil
	}
	meta := cacheMeta{Key: key, Out: outDir}
	for _, o := range job.Outputs {
		meta.Files = append(meta.Files, cacheFile{Rel: o, Kind: kindForRel(o)})
	}
	if job.LogRel != "" {
		meta.Files = append(meta.Files, cacheFile{Rel: job.LogRel, Kind: "log"})
	}
	tmpDir := filepath.Join(c.Dir, "jobs", fmt.Sprintf(".tmp-%s-%d", key[:12], os.Getpid()))
	_ = os.RemoveAll(tmpDir)
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(tmpDir)
		}
	}()
	for _, f := range meta.Files {
		src := filepath.Join(outDir, filepath.FromSlash(f.Rel))
		dst := filepath.Join(tmpDir, "files", filepath.FromSlash(f.Rel))
		if err := copyFile(src, dst); err != nil {
			return err
		}
	}
	mb, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "meta.json"), mb, 0o644); err != nil {
		return err
	}
	final := c.entryDir(key)
	if err := os.MkdirAll(filepath.Dir(final), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(final); err == nil {
		_ = os.RemoveAll(tmpDir)
		cleanup = false
		return nil
	}
	if err := os.Rename(tmpDir, final); err != nil {
		// Another worker/process may have populated it first.
		if _, statErr := os.Stat(final); statErr == nil {
			_ = os.RemoveAll(tmpDir)
			cleanup = false
			return nil
		}
		return err
	}
	cleanup = false
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
