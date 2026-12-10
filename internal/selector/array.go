package selector

// The Arr* methods edit arrays in place.
// Each selects with read semantics (paths that match nothing are a successful no-op), edits
// every selected array, and returns the document to use afterwards, because
// the root itself may be replaced. Selected values that are not arrays are
// skipped. Where one path selects several arrays, results follow
// [Selector.UniqueResultSet] order.

// Popped is one result of [Selector.ArrPop]. OK is false when the selected
// value was not an array or was an empty array, so a popped JSON null
// (Value == nil, OK == true) can be told apart from nothing popped.
type Popped struct {
	Value any
	OK    bool
}

// ArrAppend appends vals to the end of every array selected by path and returns,
// per selected value, the array's new length (-1 for a non-array). This is the
// way to grow an array; SetValues never does.
func (s *Selector) ArrAppend(root any, path string, vals ...any) (any, []int, error) {
	return s.arrayEdit(root, path, func(_ string, a []any) ([]any, error) {
		return append(a, copyAll(vals)...), nil
	})
}

// ArrInsert inserts vals before index in every array selected by path. A
// negative index counts from the end, and an index equal to the array's length
// appends. Any other out-of-range index returns [ErrIndexOutOfBounds] and no
// array is changed. Results are as for [Selector.ArrAppend].
func (s *Selector) ArrInsert(root any, path string, index int64, vals ...any) (any, []int, error) {
	// Validate every target first so the operation is all-or-nothing.
	if err := s.GetValues(root, path); err != nil {
		return root, nil, err
	}
	for _, vi := range s.UniqueResultSet() {
		if a, ok := vi.Value.([]any); ok {
			if _, ok := resolveInsertIndex(index, int64(len(a))); !ok {
				return root, nil, ErrIndexOutOfBounds
			}
		}
	}
	return s.arrayEdit(root, path, func(_ string, a []any) ([]any, error) {
		i, _ := resolveInsertIndex(index, int64(len(a)))
		out := make([]any, 0, len(a)+len(vals))
		out = append(out, a[:i]...)
		out = append(out, copyAll(vals)...)
		return append(out, a[i:]...), nil
	})
}

// ArrPop removes and returns the element at index from every array selected by
// path; pass -1 for the last element. A negative index counts from the end and
// an out-of-range index is rounded to the nearest end of the array.
//
// The result has one [Popped] per selected value.
func (s *Selector) ArrPop(root any, path string, index int64) (any, []Popped, error) {
	popped := map[string]any{}
	root, _, err := s.arrayEdit(root, path, func(p string, a []any) ([]any, error) {
		n := int64(len(a))
		if n == 0 {
			return a, nil
		}
		i := index
		if i < 0 {
			i += n
		}
		if i >= n {
			i = n - 1
		}
		if i < 0 {
			i = 0
		}
		popped[p] = a[i]
		return append(a[:i], a[i+1:]...), nil
	})
	if err != nil {
		return root, nil, err
	}
	targets := s.UniqueResultSet()
	out := make([]Popped, len(targets))
	for i, vi := range targets {
		if v, ok := popped[vi.Path]; ok {
			out[i] = Popped{Value: v, OK: true}
		}
	}
	return root, out, nil
}

// ArrTrim trims every array selected by path so it holds only the elements from
// start to stop, both inclusive, and returns each array's new length (-1 for a
// non-array).
//
// A negative start is treated as 0, stop is clamped to the last index, and if start is past the end
// or greater than stop the array is emptied. A negative stop is not counted from
// the end; it empties the array.
func (s *Selector) ArrTrim(root any, path string, start, stop int64) (any, []int, error) {
	return s.arrayEdit(root, path, func(_ string, a []any) ([]any, error) {
		n := int64(len(a))
		if n == 0 {
			return a, nil
		}
		from, to := start, stop // per-array copies: clamping must not leak
		if from < 0 {
			from = 0
		}
		if to >= n {
			to = n - 1
		}
		if from >= n || from > to {
			return []any{}, nil
		}
		return append(a[:0:0], a[from:to+1]...), nil
	})
}

// ArrClear empties every array and every object selected by path and returns
// how many were cleared. Containers that were already empty are not counted,
// and neither are scalars, which are left untouched. Matches are cleared
// deepest first, so an object that holds a selected array or object is cleared
// too and both are counted.
func (s *Selector) ArrClear(root any, path string) (any, int, error) {
	if err := s.GetValues(root, path); err != nil {
		return root, 0, err
	}
	var order []string
	for _, vi := range s.UniqueResultSet() {
		order = append(order, vi.Path)
	}
	deleteOrder(order)

	cleared := 0
	for _, p := range order {
		toks := parsePointer(p)
		cur, ok := lookup(root, toks)
		if !ok {
			continue
		}
		switch v := cur.(type) {
		case map[string]any:
			if len(v) > 0 {
				clear(v) // same map, so the parent needs no update
				cleared++
			}
		case []any:
			if len(v) == 0 {
				continue
			}
			if len(toks) == 0 {
				root = []any{}
			} else if root, ok = modify(root, toks, replaceOp([]any{})); !ok {
				continue
			}
			cleared++
		}
	}
	s.root = root
	return root, cleared, nil
}

func resolveInsertIndex(index, n int64) (int64, bool) {
	if index < 0 {
		index += n
	}
	return index, index >= 0 && index <= n
}

func copyAll(vals []any) []any {
	out := make([]any, len(vals))
	for i, v := range vals {
		out[i] = deepCopy(v)
	}
	return out
}

// arrayEdit selects with path (read semantics) and replaces each selected
// array with edit's result; edit receives the array's JSON Pointer. Deepest
// targets are edited first so that an edited inner array is what an enclosing
// selected array contains. It returns each selected value's new array length,
// or -1 for a value that is not an array.
func (s *Selector) arrayEdit(root any, path string, edit func(p string, a []any) ([]any, error)) (any, []int, error) {
	if err := s.GetValues(root, path); err != nil {
		return root, nil, err
	}
	targets := s.UniqueResultSet()
	lens := make([]int, len(targets))
	index := make(map[string]int, len(targets))
	var order []string
	for i, vi := range targets {
		lens[i] = -1
		if _, ok := vi.Value.([]any); ok {
			index[vi.Path] = i
			order = append(order, vi.Path)
		}
	}
	deleteOrder(order) // deepest first

	for _, p := range order {
		toks := parsePointer(p)
		cur, ok := lookup(root, toks)
		if !ok {
			continue
		}
		a, ok := cur.([]any)
		if !ok {
			continue
		}
		na, err := edit(p, a)
		if err != nil {
			return root, nil, err
		}
		if len(toks) == 0 {
			root = na
		} else if root, ok = modify(root, toks, replaceOp(na)); !ok {
			continue
		}
		lens[index[p]] = len(na)
	}
	s.root = root
	return root, lens, nil
}
