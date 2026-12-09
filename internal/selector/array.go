package selector

// ArrAppend appends vals to the end of every array selected by path and returns
// the document to use afterwards plus, for each selected value, the array's new
// length (in [Selector.UniqueResultSet] order). A selected value that is not an
// array is left alone and reported as -1.
func (s *Selector) ArrAppend(root any, path string, vals ...any) (any, []int, error) {
	return s.arrayEdit(root, path, vals, func(a []any, vs []any) ([]any, error) {
		return append(a, vs...), nil
	})
}

// ArrInsert inserts vals before index in every array selected by path. A
// negative index counts from the end.
//
// The index may equal the array's length (which appends); anything further out returns
// [ErrIndexOutOfBounds], and then no array is changed. Results are as for [Selector.ArrAppend].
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
	return s.arrayEdit(root, path, vals, func(a []any, vs []any) ([]any, error) {
		i, ok := resolveInsertIndex(index, int64(len(a)))
		if !ok {
			return a, ErrIndexOutOfBounds
		}
		out := make([]any, 0, int64(len(a)+len(vs)))
		out = append(out, a[:i]...)
		out = append(out, vs...)
		return append(out, a[i:]...), nil
	})
}

func resolveInsertIndex(index, n int64) (int64, bool) {
	if index < 0 {
		index += n
	}
	return index, index >= 0 && index <= n
}

// arrayEdit selects with path (read semantics) and replaces each selected
// array with edit's result. Deepest targets are edited first so that an
// edited inner array is what an enclosing selected array contains.
func (s *Selector) arrayEdit(root any, path string, vals []any, edit func(a, vs []any) ([]any, error)) (any, []int, error) {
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
		vs := make([]any, len(vals))
		for i, v := range vals {
			vs[i] = deepCopy(v)
		}
		na, err := edit(a, vs)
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
