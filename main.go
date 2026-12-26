// Command yup-split writes each field on a line of its own.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-split"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `split [OPTION]... [FILE]...

Write each field of each line on a line of its own. A field ends at a run of
blanks.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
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

func main() { cli.Main(program(), version, cli.ThisProcess()) }
