package main

import (
	"fmt"
	"io"
	"strings"

	"kule/internal/i18n"
	"kule/internal/plan"
)

// planValidate implements `kulectl plan validate [path]`.
func planValidate(args []string, stdout, stderr io.Writer) int {
	path := ""
	if len(args) > 0 {
		path = args[0]
	} else {
		found, err := plan.Find(".")
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		path = found
	}
	p, err := plan.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	chain := p.LongestChain()
	fmt.Fprintf(stdout, i18n.T("plan is valid: %d tasks, longest chain %d (%s)\n"),
		len(p.Tasks()), len(chain), strings.Join(chain, " → "))
	return 0
}
