// Command perfgate is the performance gate (#19, P2-6): the heat endpoint
// answers in under 300 ms at p95 with 10,000 controls (docs/09-acceptance.md).
//
//	perfgate gen -out DIR      write the scale boundary's OSCAL into DIR
//	perfgate run -url URL      time the heat endpoint of `horizon serve`
//
// The gate measures `horizon serve` over the scale set, served at
// `-horizon 2026-09-15`, the generator's base date, so every run measures the
// same documents in the same state. docs/testing.md has the whole sequence.
//
// run exits 0 when every class passes, 1 when the gate fails, and 2 when it
// could not measure.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/fixtures"
	"github.com/risk-sentinel/sparc-horizon/internal/keys"
	"github.com/risk-sentinel/sparc-horizon/internal/materialise"
	"github.com/risk-sentinel/sparc-horizon/internal/perf"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// liveOffsets are days from today that are neither a materialiser bucket nor
// a decision date in the scale set, so each request at one is computed live.
// TestLiveDatesAreNotBuckets holds both.
var liveOffsets = []int{3, 45, 90}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

const usage = "usage: perfgate gen -out DIR | perfgate run -url URL [flags]"

// runPrefix opens every error the run subcommand prints.
const runPrefix = "perfgate run:"

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, usage)
		return 2
	}
	switch args[0] {
	case "gen":
		return gen(args[1:], stdout, stderr)
	case "run":
		return measure(ctx, args[1:], stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "perfgate: unknown command %q\n%s\n", args[0], usage)
		return 2
	}
}

func gen(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("perfgate gen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "directory to write the scale set into")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *out == "" || fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "perfgate gen: -out DIR is required, and nothing else")
		return 2
	}
	tree, err := fixtures.NewWithShape(keys.Namespace(), fixtures.ScaleShape()).OSCAL()
	if err == nil {
		err = tree.Write(*out)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "perfgate gen:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "perfgate gen: %d files in %s; boundary %q\n", len(tree), *out, fixtures.ScaleBoundaryName)
	return 0
}

func measure(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("perfgate run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := fs.String("url", "", "the server, e.g. http://127.0.0.1:8080")
	boundary := fs.String("boundary", fixtures.ScaleBoundaryName, "name of the boundary node to measure")
	today := fs.String("today", fixtures.BaseDate.Format(view.DateLayout), "the server's today: its -horizon")
	threshold := fs.Duration("threshold", 300*time.Millisecond, "p95 every class must be under")
	minimum := fs.Int("min", 1000, "fewest requests to judge a class on")
	concurrency := fs.Int("concurrency", 8, "also report the boundary tier under this many clients; 1 for none")
	stored := fs.String("stored", joinInts(materialise.Offsets), "bucket offsets in days, as the server's HORIZON_BUCKETS")
	summary := fs.String("summary", "", "append the report to this file as Markdown (e.g. $GITHUB_STEP_SUMMARY)")
	timeout := fs.Duration("timeout", 30*time.Minute, "give up after this long")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	day, err := time.Parse(view.DateLayout, *today)
	buckets, berr := parseInts(*stored)
	switch {
	case *base == "" || fs.NArg() > 0:
		err = errors.New("-url is required, and nothing else")
	case err != nil:
		err = fmt.Errorf("-today: %w", err)
	case berr != nil:
		err = fmt.Errorf("-stored: %w", berr)
	case *minimum < 1 || *threshold <= 0 || *concurrency < 1:
		err = errors.New("-min, -threshold and -concurrency must be positive")
	}
	if err == nil {
		err = disjoint(buckets, liveOffsets)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, runPrefix, err)
		return 2
	}

	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	start := time.Now()
	r, err := perf.Run(ctx, perf.Options{
		Base: strings.TrimRight(*base, "/"), Boundary: *boundary, Today: day,
		Stored: buckets, Live: liveOffsets, Min: *minimum, Concurrency: *concurrency,
		Client: &http.Client{Timeout: time.Minute},
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, runPrefix, err)
		return 2
	}
	v := perf.Gate{Threshold: *threshold, Min: *minimum}.Judge(r)
	report := v.Markdown() + fmt.Sprintf("\nMeasured in %v.\n", time.Since(start).Round(time.Second))
	_, _ = fmt.Fprint(stdout, report)
	if *summary != "" {
		if err := appendTo(*summary, report); err != nil {
			_, _ = fmt.Fprintln(stderr, runPrefix, err)
			return 2
		}
	}
	if !v.Pass {
		return 1
	}
	return 0
}

// disjoint refuses a live offset that is also a bucket: its requests would be
// answered from the cache and counted as live.
func disjoint(buckets, live []int) error {
	for _, l := range live {
		for _, b := range buckets {
			if l == b {
				return fmt.Errorf("offset %d is both a bucket and a live date", l)
			}
		}
	}
	return nil
}

// appendTo appends text to the file at path, opened within its own directory.
func appendTo(path, text string) error {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	f, err := root.OpenFile(filepath.Base(path), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(f, text); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func joinInts(v []int) string {
	s := make([]string, len(v))
	for i, n := range v {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ",")
}

func parseInts(s string) ([]int, error) {
	var out []int
	for _, f := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || n < 0 {
			return nil, fmt.Errorf("%q is not a non-negative day count", f)
		}
		out = append(out, n)
	}
	return out, nil
}
