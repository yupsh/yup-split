// Package program describes the program yup-split, which writes each field on a line of its own.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-split"
)

const synopsis = `split [OPTION]... [FILE]...

Write each field of each line on a line of its own. A field ends at a run of
blanks.
With no FILE, or when FILE is -, read standard input.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "split",
		Summary:  "split each line into fields",
		Synopsis: synopsis,
		Build:    cli.Filter(command.Split),
		Flags: []cli.Flag[command.Settings]{
			cli.Text[command.SplitDelim]("delimiter", "d", "end a field at DELIM instead of blanks"),
		},
	}
}
