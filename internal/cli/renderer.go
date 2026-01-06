package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

type Renderer interface {
	JSON(data any) error
	Envelope(data any, next any, warnings []string) error
	Table(headers []string, rows [][]string) error
	Message(format string, args ...any) error
}

type DefaultRenderer struct {
	output Output
}

func NewRenderer(stdout, stderr io.Writer, mode OutputMode) Renderer {
	return DefaultRenderer{output: Output{Stdout: stdout, Stderr: stderr, Mode: mode}}
}

func (r DefaultRenderer) JSON(data any) error {
	return r.output.PrintJSON(data)
}

func (r DefaultRenderer) Envelope(data any, next any, warnings []string) error {
	return r.output.PrintEnvelope(Envelope{Data: data, Next: next, Warnings: warnings})
}

func (r DefaultRenderer) Table(headers []string, rows [][]string) error {
	if r.output.Mode == OutputPlain {
		fmt.Fprintln(r.output.Stdout, strings.Join(headers, "\t"))
		for _, row := range rows {
			fmt.Fprintln(r.output.Stdout, strings.Join(row, "\t"))
		}
		return nil
	}

	w := tabwriter.NewWriter(r.output.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, strings.Join(headers, "\t"))
	for _, row := range rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}
	return w.Flush()
}

func (r DefaultRenderer) Message(format string, args ...any) error {
	_, err := fmt.Fprintf(r.output.Stdout, format, args...)
	return err
}
