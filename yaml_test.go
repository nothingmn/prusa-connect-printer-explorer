package main

import (
	"fmt"
	"strconv"
	"strings"
)

// This file is a reader for the subset of YAML that module.yaml is written in: nested
// mappings, sequences of scalars, sequences of mappings, quoted strings, flow sequences
// such as `ports: [80]`, and comments.
//
// It exists because the manifest gate runs the SDK's own parser — manifest.Parse — and
// that parser takes a decoder rather than bundling one. The alternative is gopkg.in/yaml
// as a dependency of a module whose own code is standard library only, for four lines of
// a test; this is that trade made the other way. It understands the file it reads and
// refuses anything it does not, so a construct it has never seen is a red test rather
// than a silent misreading.

// yamlLine is one significant line: its indentation, its text and where it was.
type yamlLine struct {
	indent int
	text   string
	number int
}

// decodeYAML reads one document into the tree manifest.FromTree takes.
func decodeYAML(document []byte, into any) error {
	tree, err := yamlTree(document)
	if err != nil {
		return err
	}

	held, ok := into.(*map[string]any)
	if !ok {
		return fmt.Errorf("yaml: this reader fills a map[string]any, not %T", into)
	}

	*held = tree

	return nil
}

// yamlTree scans the document and parses its top-level mapping.
func yamlTree(document []byte) (map[string]any, error) {
	lines, err := scanYAML(string(document))
	if err != nil {
		return nil, err
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("yaml: the document is empty")
	}

	at := 0

	held, err := parseYAMLMapping(lines, &at, lines[0].indent)
	if err != nil {
		return nil, err
	}

	if at != len(lines) {
		return nil, fmt.Errorf("yaml: line %d is outside the document", lines[at].number)
	}

	return held, nil
}

// scanYAML drops blank lines and comments and measures each line's indentation.
func scanYAML(document string) ([]yamlLine, error) {
	held := make([]yamlLine, 0, 64)

	for number, raw := range strings.Split(document, "\n") {
		line := strings.TrimRight(raw, "\r")

		indent := 0
		for indent < len(line) && line[indent] == ' ' {
			indent++
		}

		if indent < len(line) && line[indent] == '\t' {
			return nil, fmt.Errorf("yaml: line %d is indented with a tab", number+1)
		}

		text, err := stripYAMLComment(strings.TrimSpace(line))
		if err != nil {
			return nil, fmt.Errorf("yaml: line %d: %w", number+1, err)
		}

		if text == "" {
			continue
		}

		held = append(held, yamlLine{indent: indent, text: text, number: number + 1})
	}

	return held, nil
}

// stripYAMLComment removes a trailing comment. A '#' inside a double-quoted value is part
// of the value; every other '#' that follows a space starts a comment.
func stripYAMLComment(text string) (string, error) {
	if text == "" || text[0] == '#' {
		return "", nil
	}

	var (
		held   strings.Builder
		quoted bool
	)

	for at, char := range text {
		switch {
		case char == '"':
			quoted = !quoted
			held.WriteRune(char)
		case char == '#' && !quoted && at > 0 && (text[at-1] == ' ' || text[at-1] == '	'):
			return strings.TrimSpace(held.String()), nil
		default:
			held.WriteRune(char)
		}
	}

	if quoted {
		return "", fmt.Errorf("a quoted value is not closed")
	}

	return strings.TrimSpace(held.String()), nil
}

// parseYAMLMapping reads a mapping whose keys sit at indent.
func parseYAMLMapping(lines []yamlLine, at *int, indent int) (map[string]any, error) {
	held := map[string]any{}

	for *at < len(lines) && lines[*at].indent == indent {
		line := lines[*at]

		if strings.HasPrefix(line.text, "- ") || line.text == "-" {
			return nil, fmt.Errorf("yaml: line %d is a sequence entry where a key was expected", line.number)
		}

		key, rest, ok := cutYAMLKey(line.text)
		if !ok {
			return nil, fmt.Errorf("yaml: line %d is not a `key: value` line: %q", line.number, line.text)
		}

		*at++

		if rest != "" {
			value, err := yamlScalar(rest)
			if err != nil {
				return nil, fmt.Errorf("yaml: line %d: %w", line.number, err)
			}

			held[key] = value

			continue
		}

		// An empty value is a nested block, and a block that is not there is an empty
		// one.
		if *at >= len(lines) || lines[*at].indent <= indent {
			held[key] = nil

			continue
		}

		value, err := parseYAMLBlock(lines, at, lines[*at].indent)
		if err != nil {
			return nil, err
		}

		held[key] = value
	}

	return held, nil
}

// parseYAMLSequence reads a sequence whose entries sit at indent.
func parseYAMLSequence(lines []yamlLine, at *int, indent int) ([]any, error) {
	held := []any{}

	for *at < len(lines) && lines[*at].indent == indent {
		line := lines[*at]

		if !strings.HasPrefix(line.text, "- ") && line.text != "-" {
			break
		}

		content := strings.TrimSpace(strings.TrimPrefix(line.text, "-"))

		switch {
		case content == "":
			// A sequence entry whose value is a nested block.
			*at++

			if *at >= len(lines) || lines[*at].indent <= indent {
				held = append(held, nil)

				continue
			}

			value, err := parseYAMLBlock(lines, at, lines[*at].indent)
			if err != nil {
				return nil, err
			}

			held = append(held, value)
		default:
			if _, _, ok := cutYAMLKey(content); ok {
				// A mapping entry written on the dash line: rewrite it at the entry's own
				// indentation and read it as the mapping it is.
				lines[*at] = yamlLine{indent: indent + 2, text: content, number: line.number}

				value, err := parseYAMLMapping(lines, at, indent+2)
				if err != nil {
					return nil, err
				}

				held = append(held, value)

				continue
			}

			*at++

			value, err := yamlScalar(content)
			if err != nil {
				return nil, fmt.Errorf("yaml: line %d: %w", line.number, err)
			}

			held = append(held, value)
		}
	}

	if len(held) == 0 {
		return nil, fmt.Errorf("yaml: a sequence holds no entries")
	}

	return held, nil
}

// parseYAMLBlock reads whichever of the two hangs off a key.
func parseYAMLBlock(lines []yamlLine, at *int, indent int) (any, error) {
	if strings.HasPrefix(lines[*at].text, "- ") || lines[*at].text == "-" {
		return parseYAMLSequence(lines, at, indent)
	}

	return parseYAMLMapping(lines, at, indent)
}

// cutYAMLKey splits `key: value` at the first colon that ends the key.
func cutYAMLKey(text string) (key, rest string, ok bool) {
	var (
		quoted rune
		depth  int
	)

	for at, char := range text {
		switch {
		case quoted != 0:
			if char == quoted {
				quoted = 0
			}
		case char == '"' || char == '\'':
			quoted = char
		case char == '[':
			depth++
		case char == ']':
			depth--
		case char == ':' && depth == 0:
			if at+1 == len(text) {
				return strings.TrimSpace(text[:at]), "", true
			}

			if text[at+1] == ' ' {
				return strings.TrimSpace(text[:at]), strings.TrimSpace(text[at+2:]), true
			}
		}
	}

	return "", "", false
}

// yamlScalar reads one value: a quoted string, a flow sequence, a bool, a whole number or
// free text.
func yamlScalar(text string) (any, error) {
	trimmed := strings.TrimSpace(text)

	switch {
	case trimmed == "":
		return nil, nil
	case strings.HasPrefix(trimmed, "["):
		if !strings.HasSuffix(trimmed, "]") {
			return nil, fmt.Errorf("a flow sequence is not closed: %q", trimmed)
		}

		inner := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
		if inner == "" {
			return []any{}, nil
		}

		held := []any{}

		for _, entry := range strings.Split(inner, ",") {
			value, err := yamlScalar(entry)
			if err != nil {
				return nil, err
			}

			held = append(held, value)
		}

		return held, nil
	case strings.HasPrefix(trimmed, `"`):
		if !strings.HasSuffix(trimmed, `"`) || len(trimmed) < 2 {
			return nil, fmt.Errorf("a quoted value is not closed: %q", trimmed)
		}

		value, err := strconv.Unquote(trimmed)
		if err != nil {
			return nil, fmt.Errorf("a quoted value is not readable: %w", err)
		}

		return value, nil
	case strings.HasPrefix(trimmed, "'"):
		if !strings.HasSuffix(trimmed, "'") || len(trimmed) < 2 {
			return nil, fmt.Errorf("a quoted value is not closed: %q", trimmed)
		}

		return strings.ReplaceAll(trimmed[1:len(trimmed)-1], "''", "'"), nil
	case trimmed == "true":
		return true, nil
	case trimmed == "false":
		return false, nil
	}

	if number, err := strconv.Atoi(trimmed); err == nil {
		return number, nil
	}

	return trimmed, nil
}
