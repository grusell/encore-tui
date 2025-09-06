package ui

import (
	"fmt"
	"strings"

	"github.com/rivo/tview"
)

func NewKeyHelp(keyHelp []string) *tview.TextView {
	var sb strings.Builder
	for i := 0; i < len(keyHelp)-1; i += 2 {
		sb.WriteString(
			fmt.Sprintf("  [black:white]%s[white:black] %s",
				keyHelp[i], keyHelp[i+1]))
	}
	return tview.NewTextView().
		SetSize(1, 0).
		SetText(sb.String()).
		SetDynamicColors(true)
}
