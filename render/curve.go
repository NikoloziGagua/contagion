// The SVG chart and the CSV file of the totals at every step.

package render

import (
	"fmt"
	"os"
	"strings"

	"contagion/sim"
)

// WriteCurve saves an SVG line chart of the healthy, infected and
// recovered totals at every step. The SVG is written as plain text, so
// no drawing library is needed.
func WriteCurve(path string, counts []sim.Counts, agents int) error {
	// the chart size and the margins around the plot area, in pixels
	const (
		width, height = 720, 400
		left, right   = 72.0, 24.0
		top, bottom   = 64.0, 56.0
		plotW         = width - left - right
		plotH         = height - top - bottom
	)

	steps := max(len(counts)-1, 1)

	// x and y turn a step and a number of people into a point on the
	// chart. y is flipped, because in SVG y grows downwards.
	x := func(step int) float64 {
		return left + float64(step)/float64(steps)*plotW
	}

	y := func(people int) float64 {
		return top + plotH - float64(people)/float64(agents)*plotH
	}

	// build the whole file in memory, then write it in one go
	var b strings.Builder

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" `+
		`viewBox="0 0 %d %d" font-family="sans-serif" font-size="13">`+"\n",
		width, height, width, height)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="white"/>`+"\n", width, height)
	fmt.Fprintf(&b, `<text x="%g" y="28" font-size="16" font-weight="bold">`+
		`Healthy, infected and recovered over time</text>`+"\n", left)

	// horizontal grid lines and people labels
	for k := 0; k <= 4; k++ {
		people := agents * k / 4
		fmt.Fprintf(&b, `<line x1="%g" x2="%g" y1="%.1f" y2="%.1f" stroke="#e4e4e4"/>`+"\n",
			left, left+plotW, y(people), y(people))
		fmt.Fprintf(&b, `<text x="%g" y="%.1f" text-anchor="end" fill="#555">%d</text>`+"\n",
			left-8, y(people)+4, people)
	}

	// step labels
	for k := 0; k <= 5; k++ {
		step := steps * k / 5
		fmt.Fprintf(&b, `<text x="%.1f" y="%g" text-anchor="middle" fill="#555">%d</text>`+"\n",
			x(step), top+plotH+20, step)
	}

	fmt.Fprintf(&b, `<text x="%g" y="%g" text-anchor="middle" fill="#555">Step</text>`+"\n",
		left+plotW/2, float64(height)-12)
	fmt.Fprintf(&b, `<text transform="translate(18 %g) rotate(-90)" text-anchor="middle" `+
		`fill="#555">People</text>`+"\n", top+plotH/2)

	// one line per health state
	lines := []struct {
		name   string
		colour string
		value  func(sim.Counts) int
	}{
		{"Healthy", "#378ADD", func(c sim.Counts) int { return c.S }},
		{"Infected", "#E24B4A", func(c sim.Counts) int { return c.I }},
		{"Recovered", "#8A8984", func(c sim.Counts) int { return c.R }},
	}

	for k, line := range lines {
		b.WriteString(`<polyline fill="none" stroke-width="2.5" stroke="` + line.colour + `" points="`)

		for step, c := range counts {
			fmt.Fprintf(&b, "%.1f,%.1f ", x(step), y(line.value(c)))
		}

		b.WriteString(`"/>` + "\n")

		// legend entry
		lx := left + float64(k)*120
		fmt.Fprintf(&b, `<line x1="%g" x2="%g" y1="46" y2="46" stroke="%s" stroke-width="3"/>`+"\n",
			lx, lx+20, line.colour)
		fmt.Fprintf(&b, `<text x="%g" y="50">%s</text>`+"\n", lx+26, line.name)
	}

	b.WriteString("</svg>\n")

	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// WriteCSV saves the totals at every step as comma-separated values,
// one row per step, so they can be opened in a spreadsheet.
func WriteCSV(path string, counts []sim.Counts) error {
	var b strings.Builder

	b.WriteString("step,susceptible,infected,recovered\n")

	for step, c := range counts {
		fmt.Fprintf(&b, "%d,%d,%d,%d\n", step, c.S, c.I, c.R)
	}

	return os.WriteFile(path, []byte(b.String()), 0o644)
}
