package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFlagIntSlice(t *testing.T) {
	var f FlagIntSlice
	if err := f.Set("2,0"); err != nil {
		t.Fatal(err)
	}
	if err := f.Set("5"); err != nil {
		t.Fatal(err)
	}
	if want := (FlagIntSlice{2, 0, 5}); !slices.Equal(f, want) {
		t.Errorf("got %v, want %v", f, want)
	}
	if err := f.Set("1,x"); err == nil {
		t.Error("Set(\"1,x\") succeeded, want error")
	}
}

func TestFlagRune(t *testing.T) {
	var f FlagRune
	for _, in := range []string{"|", "\t", "é"} {
		if err := f.Set(in); err != nil {
			t.Fatalf("Set(%q): %v", in, err)
		}
		if string(rune(f)) != in {
			t.Errorf("Set(%q) = %q", in, rune(f))
		}
	}
	for _, in := range []string{"", ";;"} {
		if err := f.Set(in); err == nil {
			t.Errorf("Set(%q) succeeded, want error", in)
		}
	}
}

func TestOutputMapKeys(t *testing.T) {
	if got, want := outputs.Keys(), []string{"csv", "raw", "table"}; !slices.Equal(got, want) {
		t.Errorf("Keys() = %q, want %q", got, want)
	}
}

// TestCLI builds the binary and checks its output end to end.
func TestCLI(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "csvx")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	input := filepath.Join(dir, "in.csv")
	if err := os.WriteFile(input, []byte("name,age,city\nann,30,\"phx, az\"\nbob,41,tus\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	semi := filepath.Join(dir, "semi.csv")
	if err := os.WriteFile(semi, []byte("a;b\n1;2\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		args    []string
		stdin   string
		want    string
		wantErr string
	}{
		{name: "passthrough", args: []string{input}, want: "name,age,city\nann,30,\"phx, az\"\nbob,41,tus\n"},
		{name: "include", args: []string{"-i", "2,0", input}, want: "city,name\n\"phx, az\",ann\ntus,bob\n"},
		{name: "exclude", args: []string{"-x", "1", input}, want: "name,city\nann,\"phx, az\"\nbob,tus\n"},
		{name: "raw", args: []string{"-output", "raw", "-x", "0,1", input}, want: "city\nphx, az\ntus\n"},
		{name: "table", args: []string{"-output", "table", "-i", "0,1", input}, want: "name  age\nann   30\nbob   41\n"},
		{name: "delimiter", args: []string{"-d", ";", semi}, want: "a,b\n1,2\n"},
		{name: "stdin", stdin: "x,y\n1,2\n", want: "x,y\n1,2\n"},
		{name: "print headers", args: []string{"-print-headers", "-i", "0", input}, want: "name\nann\nbob\n0    name\n"},
		{name: "non-strict skips missing", args: []string{"-strict=false", "-i", "0,9", input}, want: "name\nann\nbob\n"},
		{name: "strict errors on missing", args: []string{"-i", "9", input}, wantErr: "index 9 not found"},
		{name: "bad output", args: []string{"-output", "json", input}, wantErr: `Invalid output format="json"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(bin, tt.args...)
			// With no Stdin set, the child reads /dev/null, a character
			// device, so csvx takes its input from the file argument.
			if tt.stdin != "" {
				cmd.Stdin = strings.NewReader(tt.stdin)
			}
			var stdout, stderr strings.Builder
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("succeeded, want failure; stdout=%q", stdout.String())
				}
				if !strings.Contains(stderr.String(), tt.wantErr) {
					t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("%v; stderr=%q", err, stderr.String())
			}
			if got := stdout.String(); got != tt.want {
				t.Errorf("stdout = %q, want %q", got, tt.want)
			}
		})
	}
}
