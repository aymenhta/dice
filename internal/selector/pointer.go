package selector

import (
	"sort"
	"strconv"
	"strings"
)

// escapeToken escapes a single reference token per RFC 6901.
func escapeToken(s string) string {
	if !strings.ContainsAny(s, "~/") {
		return s
	}
	return strings.NewReplacer("~", "~0", "/", "~1").Replace(s)
}

// pointerOf builds an RFC 6901 JSON Pointer from unescaped tokens.
func pointerOf(toks []string) string {
	if len(toks) == 0 {
		return ""
	}
	var b strings.Builder
	for _, t := range toks {
		b.WriteByte('/')
		b.WriteString(escapeToken(t))
	}
	return b.String()
}

// parsePointer splits a JSON Pointer into unescaped tokens.
func parsePointer(p string) []string {
	if p == "" {
		return nil
	}
	parts := strings.Split(p[1:], "/")
	r := strings.NewReplacer("~1", "/", "~0", "~")
	for i, s := range parts {
		parts[i] = r.Replace(s)
	}
	return parts
}

// join returns a copy of path with tok appended (never aliases path).
func join(path []string, tok string) []string {
	out := make([]string, len(path)+1)
	copy(out, path)
	out[len(path)] = tok
	return out
}

// arrayIndex strictly parses an array index token.
func arrayIndex(tok string, n int) (int, bool) {
	if tok == "" || (len(tok) > 1 && tok[0] == '0') {
		return 0, false
	}
	for _, c := range tok {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	i, err := strconv.Atoi(tok)
	if err != nil || i >= n {
		return 0, false
	}
	return i, true
}

// op performs a final-step operation on a parent container and returns the
// (possibly new) parent. ok=false means nothing was changed.
type op func(parent any, key string) (newParent any, ok bool)

// modify descends toks (len >= 1) from node and applies fn at the last step.
// Maps and slices are updated in place; the returned value must be stored by
// the caller because deleting from a slice yields a new slice header.
func modify(node any, toks []string, fn op) (any, bool) {
	if len(toks) == 1 {
		return fn(node, toks[0])
	}
	switch n := node.(type) {
	case map[string]any:
		child, ok := n[toks[0]]
		if !ok {
			return node, false
		}
		nc, ok := modify(child, toks[1:], fn)
		if !ok {
			return node, false
		}
		n[toks[0]] = nc
		return n, true
	case []any:
		i, ok := arrayIndex(toks[0], len(n))
		if !ok {
			return node, false
		}
		nc, ok := modify(n[i], toks[1:], fn)
		if !ok {
			return node, false
		}
		n[i] = nc
		return n, true
	}
	return node, false
}

// replaceOp overwrites an existing member/element only (never inserts).
func replaceOp(v any) op {
	return func(parent any, key string) (any, bool) {
		switch n := parent.(type) {
		case map[string]any:
			if _, ok := n[key]; !ok {
				return parent, false
			}
			n[key] = v
			return n, true
		case []any:
			i, ok := arrayIndex(key, len(n))
			if !ok {
				return parent, false
			}
			n[i] = v
			return n, true
		}
		return parent, false
	}
}

// insertOp adds a member to an object. Arrays are never inserted into.
func insertOp(v any) op {
	return func(parent any, key string) (any, bool) {
		if n, ok := parent.(map[string]any); ok {
			n[key] = v
			return n, true
		}
		return parent, false
	}
}

// deleteOp removes an existing member or element.
func deleteOp(parent any, key string) (any, bool) {
	switch n := parent.(type) {
	case map[string]any:
		if _, ok := n[key]; !ok {
			return parent, false
		}
		delete(n, key)
		return n, true
	case []any:
		i, ok := arrayIndex(key, len(n))
		if !ok {
			return parent, false
		}
		return append(n[:i], n[i+1:]...), true
	}
	return parent, false
}

// deepCopy clones maps and slices so one value can be stored at many paths.
func deepCopy(v any) any {
	switch n := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(n))
		for k, e := range n {
			m[k] = deepCopy(e)
		}
		return m
	case []any:
		s := make([]any, len(n))
		for i, e := range n {
			s[i] = deepCopy(e)
		}
		return s
	}
	return v
}

// sortedKeys returns object keys in a deterministic order (Go maps do not preserve insertion order).
func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// deleteOrder sorts pointers so that deleting in order is always safe:
// deeper paths first, and higher array indexes before lower ones.
func deleteOrder(ptrs []string) {
	toks := make(map[string][]string, len(ptrs))
	for _, p := range ptrs {
		toks[p] = parsePointer(p)
	}
	sort.Slice(ptrs, func(i, j int) bool {
		a, b := toks[ptrs[i]], toks[ptrs[j]]
		if len(a) != len(b) {
			return len(a) > len(b)
		}
		for k := range a {
			if a[k] == b[k] {
				continue
			}
			ai, aerr := strconv.Atoi(a[k])
			bi, berr := strconv.Atoi(b[k])
			if aerr == nil && berr == nil {
				return ai > bi
			}
			return a[k] > b[k]
		}
		return false
	})
}

// lookup returns the value at toks, if it exists.
func lookup(node any, toks []string) (any, bool) {
	for _, t := range toks {
		switch n := node.(type) {
		case map[string]any:
			v, ok := n[t]
			if !ok {
				return nil, false
			}
			node = v
		case []any:
			i, ok := arrayIndex(t, len(n))
			if !ok {
				return nil, false
			}
			node = n[i]
		default:
			return nil, false
		}
	}
	return node, true
}
