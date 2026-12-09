// Package selector extends [github.com/theory/jsonpath] with the READ / INSERT / UPDATE / DELETE.
//
// A Selector evaluates RFC 9535 paths, parsed by the jsonpath package itself,
// against a document decoded by encoding/json (map[string]any, []any and scalars), and reports every
// selected value together with its location as an RFC 6901 JSON Pointer.
//
// READ:
//
//	var s selector.Selector
//	err := s.GetValues(doc, path)
//	for _, vi := range s.ResultSet() { ... vi.Value, vi.Path ... }
//
// WRITE (insert/update):
//
//	newDoc, err := s.SetValues(doc, path, newVal)
//	// s.ResultSet() = values updated, s.InsertPaths() = members created
//
// WRITE (delete):
//
//	newDoc, n, err := s.DeleteValues(doc, path)
//
// Notes:
//   - SetValues never grows an array; use [Selector.ArrAppend] and
//     [Selector.ArrInsert] (JSON.ARRAPPEND / JSON.ARRINSERT) for that.
//   - A new object key is created only when it is the last child of the path
//     and the path has no recursive descent.
//   - Only RFC 9535 syntax is accepted; a path must start with `$`.
//   - Documents are mutated in place. Because slices and the root may be
//     replaced, always continue with the document returned by write calls.
//   - Go maps are unordered, so object members are visited in sorted key
//     order rather than insertion order.
package selector

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	"github.com/theory/jsonpath"
	"github.com/theory/jsonpath/spec"
)

type mode int

const (
	modeRead mode = iota
	modeInsert
	modeUpdate
	modeInsertOrUpdate
	modeDelete
)

// ValueInfo is a (value, path) pair; Path is a JSON Pointer to Value.
type ValueInfo struct {
	Value any
	Path  string
}

// Selector is an RFC 9535 JSONPath evaluator that works in READ or WRITE mode. The zero value is ready to use; a Selector may be reused
// but is not safe for concurrent use.
type Selector struct {
	mode         mode
	root         any
	resultSet    []ValueInfo
	insertPaths  map[string]struct{}
	maxDepth     int
	emptyFanout  bool
	hadRecursive bool
	err          error
}

// GetValues is the READ entry point. The matches are in ResultSet.
func (s *Selector) GetValues(root any, path string) error {
	segs, err := s.init(root, path, modeRead)
	if err != nil {
		return err
	}
	return s.eval(segs)
}

// PrepareSetValues is stage one of a two-stage insert/update. It selects the
// values to update and the paths to insert but does not change the document;
// call [Selector.Commit] to apply the change.
func (s *Selector) PrepareSetValues(root any, path string) error {
	segs, err := s.init(root, path, modeInsertOrUpdate)
	if err != nil {
		return err
	}
	return s.eval(segs)
}

// SetValues is a single-stage insert/update. It returns the document to use
// afterwards (the root itself may have been replaced).
func (s *Selector) SetValues(root any, path string, newVal any) (any, error) {
	if err := s.PrepareSetValues(root, path); err != nil {
		return root, err
	}
	return s.Commit(newVal)
}

// Commit is stage two of an insert/update: it stores newVal at every selected
// value and at every insert path, and returns the resulting document. newVal is
// copied when it is stored more than once.
func (s *Selector) Commit(newVal any) (any, error) {
	root := s.root
	if len(s.resultSet) == 0 && len(s.insertPaths) == 0 {
		return root, s.err
	}
	updates := s.updatePointers()
	inserts := s.InsertPaths()
	total := len(updates) + len(inserts)
	use := func() any {
		if total > 1 {
			return deepCopy(newVal)
		}
		return newVal
	}
	for _, p := range updates {
		toks := parsePointer(p)
		if len(toks) == 0 {
			root = use()
			continue
		}
		// A path may vanish because another update replaced an ancestor;
		// replaceOp only updates paths that still exist.
		root, _ = modify(root, toks, replaceOp(use()))
	}
	for _, p := range inserts {
		toks := parsePointer(p)
		if len(toks) == 0 {
			continue
		}
		root, _ = modify(root, toks, insertOp(use()))
	}
	s.root = root
	return root, nil
}

// CommitInsertsOnly applies only the insert paths from a prior
// PrepareSetValues (for callers that already applied the updates themselves).
func (s *Selector) CommitInsertsOnly(newVal any) (any, error) {
	root := s.root
	inserts := s.InsertPaths()
	for _, p := range inserts {
		toks := parsePointer(p)
		if len(toks) == 0 {
			continue
		}
		v := newVal
		if len(inserts) > 1 {
			v = deepCopy(newVal)
		}
		root, _ = modify(root, toks, insertOp(v))
	}
	s.root = root
	return root, nil
}

// DeleteValues deletes every value selected by path and returns the resulting
// document and the number of values deleted. The root itself cannot be deleted.
func (s *Selector) DeleteValues(root any, path string) (any, int, error) {
	segs, err := s.init(root, path, modeDelete)
	if err != nil {
		return root, 0, err
	}
	if err = s.eval(segs); err != nil {
		return root, 0, err
	}
	if len(s.resultSet) == 0 {
		return root, 0, s.err
	}
	seen := map[string]bool{}
	var ptrs []string
	for _, vi := range s.resultSet {
		if !seen[vi.Path] {
			seen[vi.Path] = true
			ptrs = append(ptrs, vi.Path)
		}
	}
	deleteOrder(ptrs)
	deleted := 0
	for _, p := range ptrs {
		toks := parsePointer(p)
		if len(toks) == 0 {
			continue
		}
		var ok bool
		if root, ok = modify(root, toks, deleteOp); ok {
			deleted++
		}
	}
	s.root = root
	return root, deleted, nil
}

// ---- accessors ----

// HasValues reports whether any value was selected.
func (s *Selector) HasValues() bool { return len(s.resultSet) > 0 }

// HasUpdates reports whether any value is selected for update.
func (s *Selector) HasUpdates() bool { return len(s.resultSet) > 0 }

// HasInserts reports whether any insert path was found.
func (s *Selector) HasInserts() bool { return len(s.insertPaths) > 0 }

// InsertPathCount returns the number of insert paths.
func (s *Selector) InsertPathCount() int { return len(s.insertPaths) }

// MaxPathDepth returns the deepest path (in tokens) visited, including pending
// inserts; callers can use it to enforce a document depth limit before Commit.
func (s *Selector) MaxPathDepth() int { return s.maxDepth }

// EmptyFanout reports whether a wildcard/filter fanned out over an empty
// container or matched nothing.
func (s *Selector) EmptyFanout() bool { return s.emptyFanout }

// ResultSet returns the selected (value, JSON Pointer) pairs.
func (s *Selector) ResultSet() []ValueInfo { return s.resultSet }

// SelectedValues returns just the selected values.
func (s *Selector) SelectedValues() []any {
	out := make([]any, len(s.resultSet))
	for i, vi := range s.resultSet {
		out[i] = vi.Value
	}
	return out
}

// UniqueResultSet returns ResultSet without duplicate paths, first one wins.
func (s *Selector) UniqueResultSet() []ValueInfo {
	seen := make(map[string]bool, len(s.resultSet))
	out := make([]ValueInfo, 0, len(s.resultSet))
	for _, vi := range s.resultSet {
		if !seen[vi.Path] {
			seen[vi.Path] = true
			out = append(out, vi)
		}
	}
	return out
}

// InsertPaths returns the JSON Pointers of members to create, sorted.
func (s *Selector) InsertPaths() []string {
	out := make([]string, 0, len(s.insertPaths))
	for p := range s.insertPaths {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// updatePointers returns unique update pointers, omitting any pointer whose
// ancestor is also being replaced (the ancestor's replacement supersedes it).
func (s *Selector) updatePointers() []string {
	uniq := s.UniqueResultSet()
	set := make(map[string]bool, len(uniq))
	for _, vi := range uniq {
		set[vi.Path] = true
	}
	var out []string
	for _, vi := range uniq {
		toks := parsePointer(vi.Path)
		covered := false
		for i := 0; i < len(toks); i++ {
			if set[pointerOf(toks[:i])] {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, vi.Path)
		}
	}
	return out
}

// ---- evaluation ----

func (s *Selector) init(root any, path string, m mode) ([]*spec.Segment, error) {
	s.mode, s.root = m, root
	s.resultSet, s.insertPaths = nil, map[string]struct{}{}
	s.maxDepth, s.emptyFanout, s.hadRecursive, s.err = 0, false, false, nil

	p, err := jsonpath.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPath, err)
	}
	return p.Query().Segments(), nil
}

func (s *Selector) eval(segs []*spec.Segment) error {
	err := s.walk(segs, s.root, nil, false)
	if s.hadRecursive {
		s.resultSet = s.UniqueResultSet()
	}
	return err
}

type child struct {
	val any
	tok string
}

func (s *Selector) walk(segs []*spec.Segment, node any, path []string, rec bool) error {
	if len(path) > s.maxDepth {
		s.maxDepth = len(path)
	}
	if len(segs) == 0 {
		s.resultSet = append(s.resultSet, ValueInfo{Value: node, Path: pointerOf(path)})
		return nil
	}
	seg, rest := segs[0], segs[1:]
	if seg.IsDescendant() {
		s.hadRecursive = true
		return s.descend(seg, rest, node, path)
	}
	return s.applySegment(seg, rest, node, path, rec)
}

// descend implements `..`: run the segment's selectors at node and at every
// container beneath it. Only syntax errors abort; other errors end a branch.
func (s *Selector) descend(seg *spec.Segment, rest []*spec.Segment, node any, path []string) error {
	var visit func(v any, p []string) error
	visit = func(v any, p []string) error {
		switch v.(type) {
		case map[string]any, []any:
		default:
			return nil
		}
		if err := s.applySegment(seg, rest, v, p, true); IsSyntaxError(err) {
			return err
		}
		for _, c := range containerChildren(v) {
			if err := visit(c.val, join(p, c.tok)); IsSyntaxError(err) {
				return err
			}
		}
		return nil
	}
	return visit(node, path)
}

func containerChildren(v any) []child {
	switch n := v.(type) {
	case map[string]any:
		out := make([]child, 0, len(n))
		for _, k := range sortedKeys(n) {
			out = append(out, child{n[k], k})
		}
		return out
	case []any:
		out := make([]child, len(n))
		for i, e := range n {
			out[i] = child{e, strconv.Itoa(i)}
		}
		return out
	}
	return nil
}

func isSingular(sel spec.Selector) bool {
	switch sel.(type) {
	case spec.Name, spec.Index:
		return true
	}
	return false
}

func (s *Selector) applySegment(seg *spec.Segment, rest []*spec.Segment, node any, path []string, rec bool) error {
	sels := seg.Selectors()
	if len(sels) == 1 {
		kids, err := s.expand(sels[0], node, path, rec, true, len(rest) == 0)
		if err != nil {
			return err
		}
		single := isSingular(sels[0])
		for _, k := range kids {
			// A single-path chain reports its error; a fan-out only aborts
			// on syntax errors and otherwise just ends that branch.
			if err := s.walk(rest, k.val, join(path, k.tok), rec); err != nil && (single || IsSyntaxError(err)) {
				return err
			}
		}
		return nil
	}

	// Union of selectors: never inserts, branches swallow non-syntax errors.
	if s.mode != modeRead {
		allNames := true
		for _, sel := range sels {
			if _, ok := sel.(spec.Name); !ok {
				allNames = false
			}
		}
		if _, isObj := node.(map[string]any); allNames && !isObj {
			return notObject("", node, path)
		}
	}
	seen := map[string]bool{}
	for _, sel := range sels {
		kids, err := s.expand(sel, node, path, rec, false, false)
		if IsSyntaxError(err) {
			return err
		}
		for _, k := range kids {
			if seen[k.tok] {
				continue
			}
			seen[k.tok] = true
			if err := s.walk(rest, k.val, join(path, k.tok), rec); IsSyntaxError(err) {
				return err
			}
		}
	}
	return nil
}

// expand applies one selector at node and returns the children it selects.
// single is true when the selector is the segment's only selector; last is
// true when the segment is the last one in the path.
func (s *Selector) expand(sel spec.Selector, node any, path []string, rec, single, last bool) ([]child, error) {
	switch sel := sel.(type) {
	case spec.Name:
		obj, ok := node.(map[string]any)
		if !ok {
			if s.mode != modeRead {
				return nil, notObject(string(sel), node, path)
			}
			return nil, nil
		}
		name := string(sel)
		if v, ok := obj[name]; ok {
			return []child{{v, name}}, nil
		}
		if single && !rec && (s.mode == modeInsert || s.mode == modeInsertOrUpdate) {
			if !last {
				s.err = ErrPathNotExist
				return nil, ErrPathNotExist
			}
			ip := join(path, name)
			s.insertPaths[pointerOf(ip)] = struct{}{}
			if len(ip) > s.maxDepth {
				s.maxDepth = len(ip)
			}
		}
		return nil, nil

	case spec.Index:
		arr, ok := node.([]any)
		if !ok {
			return nil, nil
		}
		i := int(sel)
		if i < 0 {
			i += len(arr)
		}
		if i < 0 || i >= len(arr) {
			return nil, ErrIndexOutOfBounds
		}
		return []child{{arr[i], strconv.Itoa(i)}}, nil

	case spec.WildcardSelector:
		switch node.(type) {
		case map[string]any, []any:
			kids := containerChildren(node)
			if len(kids) == 0 {
				s.emptyFanout = true
			}
			return kids, nil
		}
		return nil, ErrInvalidUseOfWildcard

	case spec.SliceSelector:
		arr, ok := node.([]any)
		if !ok {
			return nil, ErrNotArray
		}
		return s.located(sel.SelectLocated(arr, s.root, nil), node), nil

	default: // filters, and any selector added to the spec package later
		return s.located(sel.SelectLocated(node, s.root, nil), node), nil
	}
}

// located converts the library's located nodes into children, ordering object
// members by key so that results are deterministic.
func (s *Selector) located(lns []*spec.LocatedNode, node any) []child {
	if len(lns) == 0 {
		s.emptyFanout = true
	}
	out := make([]child, 0, len(lns))
	for _, ln := range lns {
		if len(ln.Path) == 0 {
			continue
		}
		var tok string
		switch last := ln.Path[len(ln.Path)-1].(type) {
		case spec.Name:
			tok = string(last)
		case spec.Index:
			tok = strconv.Itoa(int(last))
		}
		out = append(out, child{ln.Node, tok})
	}
	if _, isObj := node.(map[string]any); isObj {
		sort.SliceStable(out, func(i, j int) bool { return out[i].tok < out[j].tok })
	}
	return out
}

// notObject builds an ErrCannotInsertIntoNonObject that says where it happened.
func notObject(name string, node any, path []string) error {
	var typ string
	switch node.(type) {
	case nil:
		typ = "null"
	case bool:
		typ = "a boolean"
	case float64, float32, int, int64, json.Number:
		typ = "a number"
	case string:
		typ = "a string"
	case []any:
		typ = "an array"
	case map[string]any:
		typ = "an object"
	default:
		typ = fmt.Sprintf("a %T", node)
	}
	what := "a member name"
	if name != "" {
		what = fmt.Sprintf("member %q", name)
	}
	msg := fmt.Sprintf("%s was applied to %s at %q", what, typ, pointerOf(path))
	if _, isStr := node.(string); isStr && len(path) == 0 {
		msg += " (is the document still an undecoded JSON string?)"
	}
	return fmt.Errorf("%w: %s", ErrCannotInsertIntoNonObject, msg)
}
