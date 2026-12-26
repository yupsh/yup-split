package program_test

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"

	"github.com/yupsh/yup-split/program"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program.New(), clitest.Files{
		"two": "x y\n",
		"n":   "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n",
	}, []clitest.Case{
		{Args: []string{"two"}, Stdin: stdin, Stdout: "x\ny\n"},
		{Args: []string{"-d2", "n"}, Stdin: stdin, Stdout: "1\n\n\n3\n4\n5\n6\n7\n8\n9\n10\n11\n1\n\n"},
	})
}
