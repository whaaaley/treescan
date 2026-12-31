package main

import (
	"fmt"
	"strings"
)

func wideFile(i int) string {
	return fmt.Sprintf("package p%d\n\nimport \"fmt\"\n\nfunc F%d(n int) int {\n\tif n > %d {\n\t\tfmt.Println(n)\n\t}\n\treturn helper(n) + len(fmt.Sprint(n))\n}\n\nfunc helper(n int) int { return n * 2 }\n", i%20, i, i)
}

func largeFile(funcs int) string {
	var b strings.Builder
	b.WriteString("package large\n\nimport \"fmt\"\n")
	for i := range funcs {
		fmt.Fprintf(&b, "\nfunc F%d(n int) int {\n\tif n > %d {\n\t\tfmt.Println(n, F%d(n-1))\n\t}\n\treturn n * %d\n}\n", i, i, max(i-1, 0), i)
	}
	return b.String()
}
