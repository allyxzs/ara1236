package main

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	r := demo()
	h := 90 + len(r.Items)*52
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"640\" height=\"%d\" viewBox=\"0 0 640 %d\">\n", h, h)
	fmt.Fprintf(&b, "<rect width=\"640\" height=\"%d\" fill=\"#06231a\"/>\n", h)
	b.WriteString("<text x=\"24\" y=\"40\" fill=\"#ffffff\" font-size=\"20\" font-weight=\"bold\">ARA 1236 · bottleneck score per asset</text>\n")
	for i, it := range r.Items {
		y := 70 + i*52
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" fill=\"#f4f1f8\" font-size=\"14\">%s %s</text>", y+16, it.ID, it.Name)
		fmt.Fprintf(&b, "<rect x=\"24\" y=\"%d\" width=\"520\" height=\"14\" rx=\"7\" fill=\"#ffffff22\"/>", y+24)
		fmt.Fprintf(&b, "<rect x=\"24\" y=\"%d\" width=\"%.1f\" height=\"14\" rx=\"7\" fill=\"#2ee6a8\"/>", y+24, 520*it.Score/100)
		fmt.Fprintf(&b, "<text x=\"556\" y=\"%d\" fill=\"#b8ff5e\" font-size=\"14\" font-weight=\"bold\">%g</text>\n", y+36, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
