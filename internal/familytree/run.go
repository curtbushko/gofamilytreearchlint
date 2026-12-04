package familytree

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const (
	lintCommand  = "lint"
	graphCommand = "graph"
	jsonFormat   = "json"
	textFormat   = "text"
)

const usage = `Usage: gofamilytreearchlint [lint|graph] [options]
Run from the Go repository root. The default command is lint.
  --format text|json  lint output (default text); graph always emits JSON
  --tags tags         comma-separated Go build tags
  --goos os           target Go operating system (default current environment)
  --goarch arch       target Go architecture (default current environment)
  --tests=false       exclude test packages (tests are checked by default)
Exit status: 0 clean/exported, 1 diagnostic errors or operational failure, 2 usage error.
Graph export includes observed violations; use lint as the hard-rule CI gate.
`

type invocation struct {
	command, format string
	build           source.Config
}

func parseInvocation(args []string, stderr io.Writer) (invocation, error) {
	command := lintCommand
	if len(args) > 0 && (args[0] == lintCommand || args[0] == graphCommand) {
		command = args[0]
		args = args[1:]
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	// FlagSet prints parse errors verbatim, including user-controlled terminal
	// escapes. Run reports its returned error through the quoted error path;
	// our Usage callback writes only the static help text to stderr.
	flags.SetOutput(io.Discard)
	format := flags.String("format", textFormat, "lint output: text or json")
	tags := flags.String("tags", "", "comma-separated Go build tags")
	goos := flags.String("goos", "", "target operating system")
	goarch := flags.String("goarch", "", "target architecture")
	tests := flags.Bool("tests", true, "include test packages")
	var usageErr error
	flags.Usage = func() { usageErr = publishOutput(stderr, []byte(usage), "usage") }
	if err := flags.Parse(args); err != nil {
		if usageErr != nil {
			return invocation{}, usageErr
		}
		return invocation{}, err
	}
	if flags.NArg() != 0 || (*format != textFormat && *format != jsonFormat) {
		return invocation{}, errors.New("unexpected arguments or unsupported format; use --help")
	}
	build := source.Config{GOOS: *goos, GOARCH: *goarch, Tests: *tests}
	if *tags != "" {
		build.BuildTags = []string{*tags}
	}
	return invocation{command: command, format: *format, build: build}, nil
}

// Run writes only complete analysis results to stdout. Operational errors go to
// stderr; diagnostics go to stdout, including when lint fails. Streams remain
// caller-owned. No files are modified and cancellation is propagated to tooling.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if stderr == nil {
		stderr = io.Discard
	}
	if err := ctx.Err(); err != nil {
		return reportFailure(stderr, err)
	}
	call, err := parseInvocation(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		reportFailure(stderr, err)
		return 2
	}
	if stdout == nil {
		return reportFailure(stderr, errors.New("nil output writer"))
	}
	result, err := Analyze(ctx, Options{Build: call.build})
	if err != nil {
		return reportFailure(stderr, err)
	}
	if call.command == graphCommand {
		err = writeGraph(stdout, result.Graph)
	} else {
		err = writeDiagnostics(stdout, call.format, result.Diagnostics)
	}
	if err != nil {
		return reportFailure(stderr, err)
	}
	if call.command == lintCommand {
		for _, diagnostic := range result.Diagnostics {
			if diagnostic.Severity == severityError {
				return 1
			}
		}
	}
	return 0
}

func reportFailure(stderr io.Writer, err error) int {
	// Quote tooling/source-derived errors to avoid terminal-control injection.
	_, _ = fmt.Fprintf(stderr, "familytree: %q\n", err.Error())
	return 1
}
