package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// digestProgram is the single unified temporary digest program copied into
// both the baseline worktree and a temporary directory inside the candidate
// module. Keeping one source guarantees both sides use the same FNV encoding.
const digestProgram = `package main

import (
	"encoding/binary"
	"fmt"
	"math"

	"valleyhaven/internal/mapgen"
)

type hasher struct{ h uint64 }

func newHasher() *hasher { return &hasher{h: 14695981039346656037} }
func (x *hasher) byte(b byte) {
	x.h ^= uint64(b)
	x.h *= 1099511628211
}
func (x *hasher) u32(v uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	for _, c := range b {
		x.byte(c)
	}
}
func (x *hasher) u64(v uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], v)
	for _, c := range b {
		x.byte(c)
	}
}
func (x *hasher) f32(v float32) { x.u32(math.Float32bits(v)) }
func (x *hasher) vec3(v mapgen.Vec3) {
	x.f32(v.X)
	x.f32(v.Y)
	x.f32(v.Z)
}

func main() {
	p := mapgen.Params{
		Seed: 427, Season: mapgen.SeasonSpring,
		ValleySize: 1.0, MountainHeight: 28.0, WaterLevel: 0.5,
		ValleyRelief: 1.0, ForestDensity: 0.5,
	}.Normalize()
	m := mapgen.Generate(p)
	if m == nil {
		fmt.Println("DIGEST_ERROR map generation failed")
		return
	}
	ht := newHasher()
	ht.f32(p.ValleySize)
	ht.f32(p.MountainHeight)
	ht.f32(p.WaterLevel)
	ht.f32(p.ValleyRelief)
	ht.f32(p.ForestDensity)
	for _, list := range [][]float32{m.Heights, m.Slope, m.Moisture, m.Forest, m.Rim, m.Lake, m.WaterSurface} {
		ht.u64(uint64(len(list)))
		for _, v := range list {
			ht.f32(v)
		}
	}
	trees := newHasher()
	for _, t := range m.Trees {
		trees.vec3(t.Pos)
		trees.f32(t.Scale)
		trees.f32(t.RotY)
		trees.byte(byte(t.Kind))
		for _, c := range t.Color {
			trees.f32(c)
		}
	}
	bushes := newHasher()
	for _, b := range m.Bushes {
		bushes.vec3(b.Pos)
		bushes.f32(b.Scale)
		bushes.f32(b.RotY)
		for _, c := range b.Color {
			bushes.f32(c)
		}
	}
	rocks := newHasher()
	for _, r := range m.Rocks {
		rocks.vec3(r.Pos)
		rocks.f32(r.Scale)
		rocks.f32(r.RotY)
		rocks.byte(r.Variant)
		for _, c := range r.Color {
			rocks.f32(c)
		}
	}
	stalks := newHasher()
	grass, flower, stalk := 0, 0, 0
	for _, t := range m.Tufts {
		stalks.vec3(t.Pos)
		stalks.f32(t.Scale)
		stalks.f32(t.RotY)
		stalks.byte(t.Kind)
		for _, c := range t.Color {
			stalks.f32(c)
		}
		switch t.Kind {
		case 0:
			grass++
		case 1:
			flower++
		case 2:
			stalk++
		}
	}
	fmt.Printf("DIGEST terrain=%016x trees=%016x bushes=%016x rocks=%016x stalks=%016x counts: trees=%d bushes=%d rocks=%d grass=%d flower=%d stalk=%d\n",
		ht.h, trees.h, bushes.h, rocks.h, stalks.h, len(m.Trees), len(m.Bushes), len(m.Rocks), grass, flower, stalk)
}
`

type digestResult struct {
	Terrain string
	Trees   string
	Bushes  string
	Rocks   string
	Stalks  string
	Counts  string
	Raw     string
}

var digestLineRe = regexp.MustCompile(`DIGEST terrain=([0-9a-f]+) trees=([0-9a-f]+) bushes=([0-9a-f]+) rocks=([0-9a-f]+) stalks=([0-9a-f]+) counts: (.*)$`)

func runDigestProgram(ctx context.Context, repoRoot string) (digestResult, error) {
	baseDir := filepath.Join(repoRoot, "scripts", "artevidence")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return digestResult{}, err
	}
	tmpDir, err := os.MkdirTemp(baseDir, "tmpdigest-")
	if err != nil {
		return digestResult{}, err
	}
	defer os.RemoveAll(tmpDir)
	if err := os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte(digestProgram), 0o644); err != nil {
		return digestResult{}, err
	}
	logPath := filepath.Join(tmpDir, "run.log")
	exit, _, err := runCommandWithTimeout(ctx, tmpDir, []string{"go", "run", "."}, map[string]string{}, logPath, 5*time.Minute)
	if err != nil {
		return digestResult{}, err
	}
	b, _ := os.ReadFile(logPath)
	raw := string(b)
	if exit != 0 {
		return digestResult{}, fmt.Errorf("digest program exit %d: %s", exit, strings.TrimSpace(raw))
	}
	for _, line := range strings.Split(raw, "\n") {
		if m := digestLineRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			return digestResult{
				Terrain: m[1], Trees: m[2], Bushes: m[3], Rocks: m[4], Stalks: m[5], Counts: m[6], Raw: strings.TrimSpace(line),
			}, nil
		}
	}
	return digestResult{}, fmt.Errorf("digest program produced no DIGEST line: %s", strings.TrimSpace(raw))
}

func deterministicCodeDiff(repo, baseRef string) ([]string, error) {
	var lines []string
	cmd := []string{"git", "-C", repo, "diff", "--name-only", baseRef, "--", "internal/mapgen", "internal/build", "internal/environment"}
	out, err := execCombined(cmd)
	if err != nil {
		return nil, err
	}
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, strings.TrimSpace(l))
		}
	}
	// Include untracked files in those directories too: they would change behavior.
	uout, err := gitOut(repo, "ls-files", "--others", "--exclude-standard", "--", "internal/mapgen", "internal/build", "internal/environment")
	if err != nil {
		return nil, err
	}
	for _, l := range strings.Split(strings.TrimSpace(uout), "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, strings.TrimSpace(l)+" (untracked)")
		}
	}
	return lines, nil
}

func execCombined(args []string) (string, error) {
	cmd := exec.Command(args[0], args[1:]...)
	b, err := cmd.CombinedOutput()
	return string(b), err
}

func runDigestSection(ctx context.Context, repo, baseDir, outDir, baseRef string, allowDiff bool) error {
	baseRes, err := runDigestProgram(ctx, baseDir)
	if err != nil {
		return fmt.Errorf("baseline digest: %w", err)
	}
	candRes, err := runDigestProgram(ctx, repo)
	if err != nil {
		return fmt.Errorf("candidate digest: %w", err)
	}
	diffLines, err := deterministicCodeDiff(repo, baseRef)
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("Determinism digest (seed 427 spring, FNV-1a 64 over map arrays and prop groups; unified temporary program on both sides)\n")
	fmt.Fprintf(&b, "base %s: %s\n", baseRef, baseRes.Raw)
	fmt.Fprintf(&b, "cand (worktree): %s\n", candRes.Raw)
	same := baseRes.Terrain == candRes.Terrain && baseRes.Trees == candRes.Trees && baseRes.Bushes == candRes.Bushes && baseRes.Rocks == candRes.Rocks && baseRes.Stalks == candRes.Stalks
	fmt.Fprintf(&b, "five-group-equal: %v\n", same)
	fmt.Fprintf(&b, "mapgen/build/environment diff between %s and candidate:\n", baseRef)
	if len(diffLines) == 0 {
		b.WriteString("  (no lines above = zero diff)\n")
	} else {
		for _, l := range diffLines {
			fmt.Fprintf(&b, "  %s\n", l)
		}
	}
	if err := os.MkdirAll(pathOut(outDir, "logs"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(pathOut(outDir, "logs", "determinism-digest.log"), []byte(b.String()), 0o644); err != nil {
		return err
	}
	if !same {
		return fmt.Errorf("determinism digest groups differ between baseline and candidate")
	}
	if len(diffLines) > 0 && !allowDiff {
		return fmt.Errorf("deterministic packages differ: %s", strings.Join(diffLines, ", "))
	}
	return nil
}
