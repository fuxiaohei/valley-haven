package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

type JobResult struct {
	ID       string        `json:"id"`
	Side     string        `json:"side,omitempty"`
	Status   string        `json:"status"` // ran|cached|failed|skipped
	Attempts int           `json:"attempts,omitempty"`
	Duration time.Duration `json:"duration_ns,omitempty"`
	LogRel   string        `json:"log,omitempty"`
	Error    string        `json:"error,omitempty"`
}

type Runner struct {
	RepoDir    string
	OutDir     string
	Cache      *Cache
	CacheOn    bool
	PlatformFP string
	SideFP     map[string]string
	Workers    int
	Force      bool
	mu         sync.Mutex
}

func filteredEnv(overrides map[string]string) []string {
	var out []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "VALLEYHAVEN_") {
			continue
		}
		out = append(out, kv)
	}
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, k+"="+overrides[k])
	}
	return out
}

// runCommandWithTimeout runs cmd with its process group killed on timeout and
// streams combined output to logPath (appending is controlled by caller by
// choosing a fresh path).
func runCommandWithTimeout(ctx context.Context, dir string, command []string, env map[string]string, logPath string, timeout time.Duration) (int, time.Duration, error) {
	if len(command) == 0 {
		return -1, 0, errors.New("empty command")
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return -1, 0, err
	}
	logFile, err := os.Create(logPath)
	if err != nil {
		return -1, 0, err
	}
	defer logFile.Close()
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Dir = dir
	cmd.Env = filteredEnv(env)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(logFile, "start error: %v\n", err)
		return -1, time.Since(start), err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var runErr error
	select {
	case <-cctx.Done():
		// Kill the whole process group so test binaries do not linger.
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
		fmt.Fprintf(logFile, "\n[artevidence] command timed out after %s\n", timeout)
		runErr = fmt.Errorf("timeout after %s", timeout)
		return -1, time.Since(start), runErr
	case runErr = <-done:
	}
	dur := time.Since(start)
	if runErr == nil {
		return 0, dur, nil
	}
	var ee *exec.ExitError
	if errors.As(runErr, &ee) {
		return ee.ExitCode(), dur, nil
	}
	return -1, dur, runErr
}

func attemptLogRel(logRel string, attempt int) string {
	if attempt <= 1 {
		return logRel
	}
	if strings.HasSuffix(logRel, ".log") {
		return strings.TrimSuffix(logRel, ".log") + fmt.Sprintf(".attempt%d.log", attempt-1)
	}
	return logRel + fmt.Sprintf(".attempt%d", attempt-1)
}

func (r *Runner) runJob(ctx context.Context, job Job) (res JobResult) {
	res = JobResult{ID: job.ID, Side: job.Side, LogRel: job.LogRel}
	start := time.Now()
	defer func() { res.Duration = time.Since(start) }()
	sideFP := r.SideFP[job.Side]
	key := jobCacheKey(job, r.PlatformFP, sideFP)
	forceJob := r.Force || job.Force
	if forceJob && r.CacheOn && job.Cacheable && r.Cache != nil {
		_ = os.RemoveAll(r.Cache.entryDir(key))
	}
	if r.CacheOn && !forceJob && job.Cacheable && r.Cache != nil {
		hit, err := r.Cache.get(key, r.OutDir, job)
		if err != nil {
			res.Status = "failed"
			res.Error = "cache restore: " + err.Error()
			return res
		}
		if hit {
			res.Status = "cached"
			fmt.Fprintf(os.Stderr, "[cache] %s\n", job.ID)
			return res
		}
	}
	attempts := job.Retries
	if attempts < 1 {
		attempts = 1
	}
	var lastErr string
	for attempt := 1; attempt <= attempts; attempt++ {
		// Remove stale outputs so a failed attempt cannot leave a previous good file.
		for _, rel := range job.Outputs {
			if strings.HasSuffix(rel, ".png") {
				_ = os.Remove(filepath.Join(r.OutDir, filepath.FromSlash(rel)))
			}
		}
		canonicalLog := filepath.Join(r.OutDir, filepath.FromSlash(job.LogRel))
		_ = os.Remove(canonicalLog)
		cmd := job.Command
		if len(cmd) == 0 {
			tt := job.TestTimeout
			if tt == "" {
				tt = "10m"
			}
			cmd = nsgoTestCommand(job.TestName, tt)
		}
		exit, _, runErr := runCommandWithTimeout(ctx, job.Workdir, cmd, job.Env, canonicalLog, job.Timeout)
		res.Attempts = attempt
		var vErr error
		if runErr != nil {
			vErr = runErr
		} else if exit != 0 {
			vErr = fmt.Errorf("exit code %d", exit)
		} else {
			vErr = validateJobOutputs(job.Validate, r.OutDir, job.Outputs, job.LogRel)
		}
		if vErr == nil {
			res.Status = "ran"
			res.Error = ""
			if r.CacheOn && job.Cacheable && r.Cache != nil {
				if err := r.Cache.put(key, r.OutDir, job); err != nil {
					fmt.Fprintf(os.Stderr, "[cache] warning: %s: store failed: %v\n", job.ID, err)
				}
			}
			return res
		}
		lastErr = vErr.Error()
		// Preserve each failed attempt's log separately before retrying.
		if attempt < attempts {
			preserved := filepath.Join(r.OutDir, filepath.FromSlash(attemptLogRel(job.LogRel, attempt+1)))
			_ = os.Rename(canonicalLog, preserved)
		}
		// Append failure context to log if validation failed after a clean exit.
		if runErr == nil && exit == 0 {
			f, ferr := os.OpenFile(canonicalLog, os.O_APPEND|os.O_WRONLY, 0o644)
			if ferr == nil {
				fmt.Fprintf(f, "\n[artevidence] validation failed: %s\n", vErr)
				_ = f.Close()
			}
		}
	}
	res.Status = "failed"
	res.Error = lastErr
	return res
}

func (r *Runner) runJobs(ctx context.Context, jobs []Job) []JobResult {
	workers := r.Workers
	if workers < 1 {
		workers = 1
	}
	ch := make(chan Job, len(jobs))
	for _, j := range jobs {
		ch <- j
	}
	close(ch)
	results := make([]JobResult, 0, len(jobs))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range ch {
				res := r.runJob(ctx, job)
				mu.Lock()
				results = append(results, res)
				mu.Unlock()
				label := res.Status
				if res.Error != "" {
					label += ": " + res.Error
				}
				fmt.Fprintf(os.Stderr, "[%s] %s (%s)\n", res.Status, job.ID, label)
			}
		}()
	}
	wg.Wait()
	sort.Slice(results, func(i, j int) bool { return results[i].ID < results[j].ID })
	return results
}

// gpuLock is a process-level + file-level advisory lock. Static sections take
// a shared lock (they may run 3 workers); motion and perf take an exclusive
// lock so they never overlap another GPU task.
type gpuLock struct {
	file *os.File
}

func acquireGPULock(path string, exclusive bool) (*gpuLock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	how := syscall.LOCK_SH
	if exclusive {
		how = syscall.LOCK_EX
	}
	if err := syscall.Flock(int(f.Fd()), how); err != nil {
		_ = f.Close()
		return nil, err
	}
	return &gpuLock{file: f}, nil
}

func (l *gpuLock) Release() {
	if l == nil || l.file == nil {
		return
	}
	_ = syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	_ = l.file.Close()
	l.file = nil
}

func runSimpleCommand(ctx context.Context, dir, logPath string, appendLog bool, env map[string]string, timeout time.Duration, command []string) (int, error) {
	if len(command) == 0 {
		return -1, errors.New("empty command")
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return -1, err
	}
	var f *os.File
	var err error
	if appendLog {
		f, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	} else {
		f, err = os.Create(logPath)
	}
	if err != nil {
		return -1, err
	}
	defer f.Close()
	fmt.Fprintf(f, "== %s ==\n", strings.Join(command, " "))
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Dir = dir
	cmd.Env = filteredEnv(env)
	cmd.Stdout = f
	cmd.Stderr = f
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(f, "start error: %v\n", err)
		fmt.Fprintf(f, "exit=-1\n")
		return -1, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var runErr error
	select {
	case <-cctx.Done():
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
		fmt.Fprintf(f, "\n[artevidence] command timed out after %s\nexit=-1\n", timeout)
		return -1, fmt.Errorf("timeout after %s", timeout)
	case runErr = <-done:
	}
	exit := 0
	if runErr != nil {
		var ee *exec.ExitError
		if errors.As(runErr, &ee) {
			exit = ee.ExitCode()
		} else {
			exit = -1
		}
	}
	fmt.Fprintf(f, "exit=%d\n", exit)
	return exit, runErr
}
