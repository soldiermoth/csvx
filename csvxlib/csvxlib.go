package csvxlib

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Writer writes CSV records to an output.
type Writer interface {
	Write([]string) error
	Flush()
}

// RecordReader reads CSV records, such as a *csv.Reader.
type RecordReader interface {
	Read() ([]string, error)
}

// TableWriter writes records as aligned, space-padded columns.
type TableWriter struct{ tabwriter.Writer }

// NewTableWriter returns a TableWriter that writes to w.
func NewTableWriter(w io.Writer) *TableWriter {
	var tw TableWriter
	tw.Init(w, 5, 4, 2, ' ', tabwriter.TabIndent)
	return &tw
}

func (t *TableWriter) Flush() { t.Writer.Flush() }
func (t *TableWriter) Write(line []string) error {
	fmt.Fprintln(&t.Writer, strings.Join(line, "\t"))
	return nil
}

// RawCSVWriter joins fields with commas without any quoting.
type RawCSVWriter struct{ io.Writer }

func (RawCSVWriter) Flush() {}
func (r RawCSVWriter) Write(line []string) error {
	fmt.Fprintln(r.Writer, strings.Join(line, ","))
	return nil
}

// Transformer changes a record before it is written.
type Transformer interface {
	Transform([]string) ([]string, error)
}

// ExcludeIndicies drops the fields at the listed indices.
type ExcludeIndicies struct {
	List []int
	set  map[int]struct{}
}

func (i *ExcludeIndicies) Transform(in []string) ([]string, error) {
	if len(i.List) == 0 {
		return in, nil
	}
	if i.set == nil {
		i.set = map[int]struct{}{}
		for _, j := range i.List {
			i.set[j] = struct{}{}
		}
	}
	out := make([]string, 0, len(in))
	for j, s := range in {
		if _, ok := i.set[j]; !ok {
			out = append(out, s)
		}
	}
	return out, nil
}

// IncludeIndicies keeps only the fields at the listed indices, in list order.
// With Strict set, a missing index is an error; otherwise it is skipped.
type IncludeIndicies struct {
	List   []int
	Strict bool
}

func (i IncludeIndicies) Transform(in []string) ([]string, error) {
	if len(i.List) == 0 {
		return in, nil
	}
	out := make([]string, 0, len(in))
	for _, j := range i.List {
		if j >= len(in) {
			if i.Strict {
				return nil, fmt.Errorf("index %d not found", j)
			}
			continue
		}
		out = append(out, in[j])
	}
	return out, nil
}

// Tracker remembers the first record it sees as the headers.
type Tracker struct{ Headers []string }

func (t *Tracker) Transform(in []string) ([]string, error) {
	if len(t.Headers) == 0 {
		t.Headers = in
	}
	return in, nil
}

// Pipe reads records from r, applies each transform in order and writes the
// result to out. It returns the first read or transform error, which is
// io.EOF when the input ends normally.
func Pipe(r RecordReader, out Writer, transforms ...Transformer) error {
	for {
		record, err := r.Read()
		if err != nil {
			return err
		}
		for _, t := range transforms {
			next, err := t.Transform(record)
			if err != nil {
				return fmt.Errorf("problem with record=%#v err=%w", record, err)
			}
			record = next
		}
		out.Write(record)
	}
}
