// fgpack-finish finishes the .fgpack leftovers in a directory the way FitGirl's
// installer would:
//
//   - NN.fgpack + NN.fgpack.x2: apply the x2 sparse patch, then remux the
//     result from chained Ogg Vorbis into an FSB5 sound bank (fsb.exe).
//   - inner.fgpack.x5 with a gapless 1..N run of NN.fgpack chunks: merge the
//     chunks into the first via x6, rename it to inner.fgpack and apply the
//     HDIFF13 patch (uncompressed variant only).
//
// Anything else .fgpack-family is reported, not guessed at.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"fgpack-finish/internal/fsb"
	"fgpack-finish/internal/x2"
	"fgpack-finish/internal/x5"
	"fgpack-finish/internal/x6"
)

var fgpackNamePattern = regexp.MustCompile(`^\d+\.fgpack$`)

func main() {
	verbose := flag.Bool("v", false, "verbose logging")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: fgpack-finish <game-dir>")
		os.Exit(2)
	}

	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	if err := run(flag.Arg(0)); err != nil {
		slog.Error("fgpack-finish failed", "err", err)
		os.Exit(1)
	}
}

func run(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read dir: %w", err)
	}

	var patched, remuxed, skipped, leftover int
	for _, e := range entries {
		if e.IsDir() || !fgpackNamePattern.MatchString(e.Name()) {
			continue
		}
		name := e.Name()
		fgpackPath := filepath.Join(dir, name)
		patchPath := fgpackPath + ".x2"

		old, err := os.ReadFile(fgpackPath)
		if err != nil {
			slog.Warn("skip: cannot read fgpack", "file", name, "err", err)
			skipped++
			continue
		}
		patch, err := os.ReadFile(patchPath)
		if err != nil {
			// No .x2 sidecar for this one: nothing to do, leave it alone.
			continue
		}

		applied, err := x2.Apply(old, patch)
		if err != nil {
			slog.Warn("skip: x2 patch failed", "file", name, "err", err)
			skipped++
			continue
		}

		final := applied
		kind := "x2-only"
		var out bytes.Buffer
		remuxErr := fsb.Remux(context.Background(), &out, bytes.NewReader(applied))
		if remuxErr == nil && looksLikeFSB5(out.Bytes()) {
			final = out.Bytes()
			kind = "x2+fsb"
			remuxed++
		} else if remuxErr != nil {
			slog.Debug("not a remuxable ogg vorbis stream, keeping x2-only result", "file", name, "err", remuxErr)
		}

		if err := writeAtomic(fgpackPath, final); err != nil {
			slog.Warn("skip: write failed", "file", name, "err", err)
			skipped++
			continue
		}
		if err := os.Remove(patchPath); err != nil {
			slog.Warn("patched but could not remove sidecar .x2", "file", name, "err", err)
		}
		slog.Info("finished", "file", name, "kind", kind, "in", len(old), "out", len(final))
		patched++
	}

	merged, x5Patched, mergeErr := mergeInner(dir)
	if mergeErr != nil {
		slog.Warn("inner.fgpack merge failed, leaving chunks as-is", "err", mergeErr)
	}

	// Report any .fgpack-family file left unhandled. Re-list the directory,
	// since the earlier listing predates this run's deletions.
	after, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read dir: %w", err)
	}
	for _, e := range after {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.Contains(n, ".fgpack") && !fgpackNamePattern.MatchString(n) && n != "inner.fgpack" {
			leftover++
			slog.Warn("leftover, not handled (needs the setup.exe reconstruction-record sequence)", "file", n)
		}
	}

	slog.Info("fgpack-finish summary",
		"patched", patched, "remuxed_to_fsb5", remuxed, "skipped", skipped,
		"merged_into_inner_fgpack", merged, "inner_fgpack_x5_patched", x5Patched,
		"unhandled_leftover", leftover)
	return nil
}

// mergeInner merges every NN.fgpack chunk into the first via x6, renames it to
// inner.fgpack and patches it with inner.fgpack.x5. merged reports whether the
// merge happened, x5Patched whether the patch also succeeded.
func mergeInner(dir string) (merged, x5Patched bool, err error) {
	innerX5Path := filepath.Join(dir, "inner.fgpack.x5")
	if _, err := os.Stat(innerX5Path); err != nil {
		return false, false, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, false, fmt.Errorf("read dir: %w", err)
	}

	type chunk struct {
		n    int
		name string
	}
	var chunks []chunk
	for _, e := range entries {
		if e.IsDir() || !fgpackNamePattern.MatchString(e.Name()) {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSuffix(e.Name(), ".fgpack"))
		if err != nil {
			continue
		}
		chunks = append(chunks, chunk{n, e.Name()})
	}
	if len(chunks) == 0 {
		slog.Warn("inner.fgpack.x5 present but no NN.fgpack chunks found to merge", "file", "inner.fgpack.x5")
		return false, false, nil
	}
	sort.Slice(chunks, func(i, j int) bool { return chunks[i].n < chunks[j].n })
	for i, c := range chunks {
		if c.n != chunks[0].n+i {
			slog.Warn("NN.fgpack chunks are not a gapless sequence, not guessing at a merge order", "file", c.name)
			return false, false, nil
		}
	}

	firstPath := filepath.Join(dir, chunks[0].name)
	acc, err := os.ReadFile(firstPath)
	if err != nil {
		return false, false, fmt.Errorf("read %s: %w", chunks[0].name, err)
	}
	for _, c := range chunks[1:] {
		p := filepath.Join(dir, c.name)
		part, err := os.ReadFile(p)
		if err != nil {
			return false, false, fmt.Errorf("read %s: %w", c.name, err)
		}
		acc, err = x6.Apply(acc, len(acc), part)
		if err != nil {
			return false, false, fmt.Errorf("x6 merge %s: %w", c.name, err)
		}
		if err := os.Remove(p); err != nil {
			slog.Warn("merged but could not remove source chunk", "file", c.name, "err", err)
		}
	}

	innerPath := filepath.Join(dir, "inner.fgpack")
	if err := writeAtomic(innerPath, acc); err != nil {
		return false, false, fmt.Errorf("write inner.fgpack: %w", err)
	}
	if chunks[0].name != "inner.fgpack" {
		if err := os.Remove(firstPath); err != nil {
			slog.Warn("wrote inner.fgpack but could not remove source chunk", "file", chunks[0].name, "err", err)
		}
	}
	slog.Info("merged chunks into inner.fgpack", "chunks", len(chunks), "size", len(acc))

	diff, err := os.ReadFile(innerX5Path)
	if err != nil {
		return true, false, fmt.Errorf("read inner.fgpack.x5: %w", err)
	}
	patchedBytes, err := x5.Apply(context.Background(), acc, diff)
	if err != nil {
		slog.Warn("inner.fgpack.x5 patch failed (likely a compressed HDIFF13 variant, not supported)", "err", err)
		return true, false, nil
	}
	if err := writeAtomic(innerPath, patchedBytes); err != nil {
		return true, false, fmt.Errorf("write patched inner.fgpack: %w", err)
	}
	if err := os.Remove(innerX5Path); err != nil {
		slog.Warn("patched inner.fgpack but could not remove inner.fgpack.x5", "err", err)
	}
	slog.Info("patched inner.fgpack with inner.fgpack.x5", "in", len(acc), "out", len(patchedBytes))
	return true, true, nil
}

func looksLikeFSB5(b []byte) bool {
	return len(b) >= 4 && string(b[:4]) == "FSB5"
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".fgpack-finish-tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
