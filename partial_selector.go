package validator

import "strings"

// fieldPathToken is one segment of a partial-validation path. Field segments
// are struct field names; index segments are the contents of [...] groups.
type fieldPathToken struct {
	kind fieldPathTokenKind
	text string
}

type fieldPathTokenKind uint8

const (
	fieldPathTokenField fieldPathTokenKind = iota
	fieldPathTokenIndex
)

type fieldPath struct {
	tokens []fieldPathToken
}

// fieldSelector is the compiled form of the include/exclude list passed to
// StructPartial or StructExcept. Paths are matched at field and collection
// boundaries, never by raw string prefixes, so a selection for "Item" does not
// leak into a sibling named "ItemExtra".
type fieldSelector struct {
	paths []fieldPath
}

func newFieldSelector(root string, fields []string) *fieldSelector {
	s := &fieldSelector{paths: make([]fieldPath, 0, len(fields))}

	for _, field := range fields {
		if len(field) == 0 {
			continue
		}

		path := field
		if len(root) > 0 {
			if len(path) > len(root) && strings.HasPrefix(path, root) &&
				(path[len(root)] == '.' || path[len(root)] == '[') {
				// Already qualified with the root type name, as returned by
				// FieldError.StructNamespace.
			} else {
				path = root + "." + field
			}
		}

		s.paths = append(s.paths, fieldPath{tokens: parseFieldPath(path)})
	}

	return s
}

func parseFieldPath(path string) []fieldPathToken {
	tokens := make([]fieldPathToken, 0, strings.Count(path, ".")+1)

	for i := 0; i < len(path); {
		switch path[i] {
		case '.':
			i++
		case '[':
			end := strings.IndexByte(path[i+1:], ']')
			if end == -1 {
				tokens = append(tokens, fieldPathToken{kind: fieldPathTokenField, text: path[i:]})
				return tokens
			}

			end += i + 1
			tokens = append(tokens, fieldPathToken{kind: fieldPathTokenIndex, text: path[i+1 : end]})
			i = end + 1
		default:
			end := i
			for end < len(path) && path[end] != '.' && path[end] != '[' {
				end++
			}

			tokens = append(tokens, fieldPathToken{kind: fieldPathTokenField, text: path[i:end]})
			i = end
		}
	}

	return tokens
}

// relation reports whether actual is related to the selector and whether the
// selector covers actual as a complete subtree. An ancestor of a selected path
// is related but not covered: it must still be traversed, even though the
// selector does not select all of its descendants. Omitted indexes are
// wildcards, so "Items.Name" reaches Name in every element of Items.
func (s *fieldSelector) relation(prefix []byte, name string) (related bool, covered bool) {
	if s == nil {
		return false, false
	}

	actual := append(prefix, name...)

	for i := range s.paths {
		r, c := matchFieldPath(s.paths[i].tokens, actual)
		if c {
			return true, true
		}
		if r {
			related = true
		}
	}

	return related, false
}

func matchFieldPath(tokens []fieldPathToken, actual []byte) (related bool, covered bool) {
	ti := 0
	ai := 0

	for ti < len(tokens) {
		if ai >= len(actual) {
			// The actual field is an ancestor of the selected path.
			return true, false
		}

		switch actual[ai] {
		case '.':
			ai++
		case '[':
			end := indexByte(actual[ai+1:], ']')
			if end == -1 {
				return false, false
			}
			end += ai + 1

			if tokens[ti].kind != fieldPathTokenIndex {
				// The selector omitted this collection index/key.
				ai = end + 1
				continue
			}

			if !equalStringBytes(tokens[ti].text, actual[ai+1:end]) {
				return false, false
			}

			ti++
			ai = end + 1
		default:
			end := ai
			for end < len(actual) && actual[end] != '.' && actual[end] != '[' {
				end++
			}

			if tokens[ti].kind != fieldPathTokenField ||
				!equalStringBytes(tokens[ti].text, actual[ai:end]) {
				return false, false
			}

			ti++
			ai = end
		}
	}

	// The selector ended here, so it covers this field and everything below it.
	return true, true
}

func indexByte(b []byte, c byte) int {
	for i := range b {
		if b[i] == c {
			return i
		}
	}
	return -1
}

func equalStringBytes(s string, b []byte) bool {
	if len(s) != len(b) {
		return false
	}

	for i := range b {
		if s[i] != b[i] {
			return false
		}
	}

	return true
}
