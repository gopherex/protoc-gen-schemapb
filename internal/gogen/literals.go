package gogen

import (
	"go/scanner"
	"go/token"
	"strconv"
	"strings"
)

// expandSchemas replaces only string tokens, never matching text in comments.
// Formatting long left-associative concatenations makes go/printer repeatedly
// walk the same subtrees. Format their skeleton instead, then use the old
// 48-byte chunks and continuation indentation in a single lexical pass.
func expandSchemas(content string, schemas map[string][]byte) (string, int) {
	var scan scanner.Scanner

	file := token.NewFileSet().AddFile("", -1, len(content))
	scan.Init(file, []byte(content), nil, 0)

	var output strings.Builder

	var end, count int

	for pos, tok, lit := scan.Scan(); tok != token.EOF; pos, tok, lit = scan.Scan() {
		if tok != token.STRING {
			continue
		}

		raw, ok := schemas[lit]
		if !ok {
			continue
		}

		start := file.Offset(pos)
		output.WriteString(content[end:start])
		writeLiteral(&output, raw)

		end = start + len(lit)
		count++
	}

	if count == 0 {
		return content, 0
	}

	output.WriteString(content[end:])

	return output.String(), count
}

func writeLiteral(out *strings.Builder, raw []byte) {
	const chunk = 48

	for len(raw) > chunk {
		out.WriteString(strconv.Quote(string(raw[:chunk])))
		out.WriteString(" +\n\t\t")

		raw = raw[chunk:]
	}

	out.WriteString(strconv.Quote(string(raw)))
}
