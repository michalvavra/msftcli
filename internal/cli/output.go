package cli

import (
	"encoding/json"
	"errors"
	"io"
)

type OutputMode int

const (
	OutputDefault OutputMode = iota
	OutputJSON
	OutputPlain
)

type Envelope struct {
	Data     any      `json:"data"`
	Next     any      `json:"next,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

type Output struct {
	Stdout io.Writer
	Stderr io.Writer
	Mode   OutputMode
}

func ResolveOutputMode(jsonFlag, plainFlag bool) (OutputMode, error) {
	if jsonFlag && plainFlag {
		return OutputDefault, errors.New("cannot combine --json and --plain")
	}
	if jsonFlag {
		return OutputJSON, nil
	}
	if plainFlag {
		return OutputPlain, nil
	}
	return OutputDefault, nil
}

func (o Output) PrintJSON(data any) error {
	enc := json.NewEncoder(o.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(Envelope{Data: data})
}

func (o Output) PrintEnvelope(env Envelope) error {
	enc := json.NewEncoder(o.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(env)
}
