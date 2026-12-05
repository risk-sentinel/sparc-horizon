package ledger

import (
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TM-2: what-if overlays are handed a Reader, and a Reader cannot write. That
// is held by the type system rather than by review, so the test is that code
// which tries does not type-check (`go vet` type-checks before it vets, and
// needs no output file). If someone later gives Reader a way to write,
// one of these programs starts compiling and the test fails.
func TestAReaderCannotWrite(t *testing.T) {
	build := func(cmd *exec.Cmd) (string, error) {
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	ctx := t.Context()

	if out, err := build(exec.CommandContext(ctx, "go", "vet", "./testdata/tm2/control")); err != nil {
		t.Fatalf("the control program does not compile, so the refusals below prove nothing:\n%s", out)
	}
	for _, c := range []struct {
		dir  string
		cmd  *exec.Cmd
		want string
	}{
		{"append", exec.CommandContext(ctx, "go", "vet", "./testdata/tm2/append"), "r.Append undefined"},
		{"db", exec.CommandContext(ctx, "go", "vet", "./testdata/tm2/db"), "r.db undefined"},
	} {
		out, err := build(c.cmd)
		if err == nil {
			t.Errorf("testdata/tm2/%s compiled: a Reader can now write, which breaks TM-2", c.dir)
			continue
		}
		if !strings.Contains(out, c.want) {
			t.Errorf("testdata/tm2/%s failed for another reason; want %q in:\n%s", c.dir, c.want, out)
		}
	}
}

// The compile test covers the two ways in it names. This covers the rest: a
// method added to Reader, or an exported field, fails here until someone
// has decided it cannot write and added it to the list.
func TestReaderExposesOnlyReads(t *testing.T) {
	var got []string
	rt := reflect.TypeFor[*Reader]()
	for i := range rt.NumMethod() {
		got = append(got, rt.Method(i).Name)
	}
	want := []string{"Close", "Documents", "Events", "Grants", "Head", "LastDigest", "Verify"}
	if !slices.Equal(got, want) {
		t.Errorf("*Reader's methods are %v, want %v", got, want)
	}
	for f := range reflect.TypeFor[Reader]().Fields() {
		if f.IsExported() {
			t.Errorf("Reader exports field %s", f.Name)
		}
	}
}
