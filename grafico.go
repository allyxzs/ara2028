package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders demo scores as deterministic bars.
func ChartSVG(r Result) string {
	var b strings.Builder
	height := 90 + len(r.Items)*44
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" font-family=\"sans-serif\">\n", height)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" rx=\"24\" fill=\"#0b0f1a\"/>\n", height)
	fmt.Fprintf(&b, "<text x=\"28\" y=\"42\" font-size=\"24\" font-weight=\"bold\" fill=\"#f8fafc\">ARA 2028 — Smart Traffic Signal Lab</text>\n")
	for i, it := range r.Items {
		y := 66 + i*44
		w := it.Score * 4.2
		fmt.Fprintf(&b, "<text x=\"28\" y=\"%d\" font-size=\"14\" fill=\"#cbd5e1\">%s</text>\n", y+16, html.EscapeString(it.Name))
		fmt.Fprintf(&b, "<rect x=\"250\" y=\"%d\" width=\"420\" height=\"18\" rx=\"9\" fill=\"#1e293b\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"250\" y=\"%d\" width=\"%.1f\" height=\"18\" rx=\"9\" fill=\"#c084fc\"/>\n", y, w)
		fmt.Fprintf(&b, "<text x=\"682\" y=\"%d\" font-size=\"14\" fill=\"#f8fafc\">%.1f</text>\n", y+16, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
