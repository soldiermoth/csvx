package csvxlib

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestIncludeIndicies(t *testing.T) {
	in := []string{"a", "b", "c"}
	tests := []struct {
		name    string
		tr      IncludeIndicies
		want    []string
		wantErr bool
	}{
		{name: "empty list passes through", tr: IncludeIndicies{}, want: in},
		{name: "keeps list order", tr: IncludeIndicies{List: []int{2, 0}}, want: []string{"c", "a"}},
		{name: "repeats allowed", tr: IncludeIndicies{List: []int{1, 1}}, want: []string{"b", "b"}},
		{name: "missing index skipped when not strict", tr: IncludeIndicies{List: []int{0, 5}}, want: []string{"a"}},
		{name: "missing index errors when strict", tr: IncludeIndicies{List: []int{0, 5}, Strict: true}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.tr.Transform(in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Transform() err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !slices.Equal(got, tt.want) {
				t.Errorf("Transform() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExcludeIndicies(t *testing.T) {
	in := []string{"a", "b", "c", "d"}
	tests := []struct {
		name string
		list []int
		want []string
	}{
		{name: "empty list passes through", want: in},
		{name: "drops listed", list: []int{1, 3}, want: []string{"a", "c"}},
		{name: "out of range ignored", list: []int{9}, want: in},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &ExcludeIndicies{List: tt.list}
			// Run twice so the cached set is exercised.
			for range 2 {
				got, err := tr.Transform(in)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(got, tt.want) {
					t.Errorf("Transform() = %q, want %q", got, tt.want)
				}
			}
		})
	}
}

func TestTracker(t *testing.T) {
	var tr Tracker
	for _, rec := range [][]string{{"h1", "h2"}, {"v1", "v2"}} {
		if _, err := tr.Transform(rec); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"h1", "h2"}; !slices.Equal(tr.Headers, want) {
		t.Errorf("Headers = %q, want %q", tr.Headers, want)
	}
}

func TestWriters(t *testing.T) {
	tests := []struct {
		name      string
		newWriter func(io.Writer) Writer
		want      string
	}{
		{
			name:      "raw",
			newWriter: func(w io.Writer) Writer { return RawCSVWriter{Writer: w} },
			want:      "name,city\nann,phx, az\n",
		},
		{
			name:      "table",
			newWriter: func(w io.Writer) Writer { return NewTableWriter(w) },
			want:      "name  city\nann   phx, az\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			w := tt.newWriter(&buf)
			for _, rec := range [][]string{{"name", "city"}, {"ann", "phx, az"}} {
				if err := w.Write(rec); err != nil {
					t.Fatal(err)
				}
			}
			w.Flush()
			if got := buf.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPipe(t *testing.T) {
	const input = "a,b,c\n1,2,3\n"
	t.Run("applies transforms in order", func(t *testing.T) {
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		err := Pipe(csv.NewReader(strings.NewReader(input)), w,
			&ExcludeIndicies{List: []int{0}},
			IncludeIndicies{List: []int{1, 0}},
		)
		w.Flush()
		if !errors.Is(err, io.EOF) {
			t.Fatalf("Pipe() err = %v, want io.EOF", err)
		}
		if got, want := buf.String(), "c,b\n3,2\n"; got != want {
			t.Errorf("output = %q, want %q", got, want)
		}
	})
	t.Run("transform error names the input record", func(t *testing.T) {
		var buf bytes.Buffer
		err := Pipe(csv.NewReader(strings.NewReader(input)), RawCSVWriter{Writer: &buf},
			IncludeIndicies{List: []int{7}, Strict: true},
		)
		if err == nil || errors.Is(err, io.EOF) {
			t.Fatalf("Pipe() err = %v, want transform error", err)
		}
		if !strings.Contains(err.Error(), `"a", "b", "c"`) {
			t.Errorf("error %q does not include the failing record", err)
		}
		if buf.Len() != 0 {
			t.Errorf("wrote %q before the error, want nothing", buf.String())
		}
	})
}
