package rustgen

import (
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

func moduleParts(pkg protoreflect.FullName) []string {
	var names []string

	for part := range strings.SplitSeq(string(pkg), ".") {
		if part != "" {
			names = append(names, rustName(part, false))
		}
	}

	return names
}

func typePath(desc protoreflect.MessageDescriptor) string {
	pkg := desc.ParentFile().Package()

	full := string(desc.FullName())
	if pkg != "" {
		full = strings.TrimPrefix(full, string(pkg)+".")
	}

	parts := append([]string{"crate"}, moduleParts(pkg)...)

	names := strings.Split(full, ".")
	for i, name := range names {
		parts = append(parts, rustName(name, i == len(names)-1))
	}

	return strings.Join(parts, "::")
}

// Protobuf identifiers are ASCII; prost uses heck's word boundaries. Digits
// carry the last letter's case, e.g. ABC123Def456 and HTTP2Server.
func words(name string) []string {
	segments := strings.Split(name, "_")

	parts := make([]string, 0, len(segments))
	for _, word := range segments {
		if word == "" {
			continue
		}

		start := 0

		var last byte

		for i := range len(word) {
			c := word[i]

			next := last
			if upper(c) || lower(c) {
				next = c
			}

			switch {
			case i+1 < len(word) && lower(next) && upper(word[i+1]):
				parts = append(parts, word[start:i+1])
				start, last = i+1, 0
			case i+1 < len(word) && upper(last) && upper(c) && lower(word[i+1]):
				parts = append(parts, word[start:i])
				start, last = i, 0
			default:
				last = next
			}
		}

		parts = append(parts, word[start:])
	}

	return parts
}

func upper(c byte) bool { return c >= 'A' && c <= 'Z' }
func lower(c byte) bool { return c >= 'a' && c <= 'z' }

func rustName(name string, camel bool) string {
	parts := words(name)
	for i, part := range parts {
		part = strings.ToLower(part)
		if camel {
			part = strings.ToUpper(part[:1]) + part[1:]
		}

		parts[i] = part
	}

	sep := "_"
	if camel {
		sep = ""
	}

	ident := strings.Join(parts, sep)
	switch ident {
	case "", "_", "crate", "extern", "self", "Self", "super":
		return ident + "_"
	case "as", "async", "await", "break", "const", "continue", "dyn", "else", "enum", "false",
		"fn", "for", "gen", "if", "impl", "in", "let", "loop", "match", "mod", "move", "mut", "pub",
		"ref", "return", "static", "struct", "trait", "true", "type", "unsafe", "use", "where", "while",
		"abstract", "become", "box", "do", "final", "macro", "override", "priv", "typeof", "unsized",
		"virtual", "yield", "try":
		return "r#" + ident
	}

	if ident[0] >= '0' && ident[0] <= '9' {
		return "_" + ident
	}

	return ident
}
