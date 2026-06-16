// Package output renders results for the terminal. Color is enabled only when
// the destination is a real terminal, so piped or redirected output stays
// plain and machine-friendly.
package output

import (
	"fmt"
	"io"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/mattn/go-isatty"

	"github.com/kaayran/go-ez-currency/internal/rates"
)

// Renderer writes formatted output to an io.Writer.
type Renderer struct {
	w     io.Writer
	color bool
}

var (
	amountStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10")) // green
	resultStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12")) // blue
	metaStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))             // gray
	codeStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14")) // cyan
)

// New returns a Renderer for w. Color is turned on when w is a terminal.
func New(w io.Writer) *Renderer {
	return &Renderer{w: w, color: isTerminal(w)}
}

// Result prints a single conversion, e.g.:
//
//	100.00 USD = 86.19 EUR  (rate 0.86186 on 2026-06-16)
func (r *Renderer) Result(amount float64, from string, res rates.Rate) {
	converted := rates.Convert(amount, res.Value)

	left := r.style(amountStyle, fmt.Sprintf("%.2f %s", amount, from))
	right := r.style(resultStyle, fmt.Sprintf("%.2f %s", converted, res.Quote))
	meta := r.style(metaStyle, fmt.Sprintf("(rate %g on %s)", res.Value, res.Date))

	_, _ = fmt.Fprintf(r.w, "%s = %s  %s\n", left, right, meta)
}

// Currencies prints the supported currencies, one per line.
func (r *Renderer) Currencies(list []rates.Currency) {
	for _, c := range list {
		code := r.style(codeStyle, c.Code)

		name := c.Name
		if c.Symbol != "" {
			name = fmt.Sprintf("%s (%s)", c.Name, c.Symbol)
		}

		_, _ = fmt.Fprintf(r.w, "%s  %s\n", code, name)
	}
}

// style applies s to text only when color is enabled.
func (r *Renderer) style(s lipgloss.Style, text string) string {
	if !r.color {
		return text
	}

	return s.Render(text)
}

// isTerminal reports whether w is an interactive terminal, which is the signal
// to enable color.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}

	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}
