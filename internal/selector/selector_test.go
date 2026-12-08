package selector

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func doc(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func js(v any) string { b, _ := json.Marshal(v); return string(b) }

const store = `{"store":{"book":[
 {"title":"A","price":8,"author":"x"},
 {"title":"B","price":12,"author":"y"},
 {"title":"C","price":5}],
 "bicycle":{"color":"red"}},"n":1}`

func paths(s *Selector) []string {
	var out []string
	for _, vi := range s.ResultSet() {
		out = append(out, vi.Path)
	}
	return out
}

func TestGetValues(t *testing.T) {
	tests := []struct {
		name, path string
		want       []string
	}{
		{"v2 child", "$.store.bicycle.color", []string{"/store/bicycle/color"}},
		{"v2 wildcard", "$.store.book[*].author", []string{"/store/book/0/author", "/store/book/1/author"}},
		{"v2 filter", "$.store.book[?(@.price>6)].title", []string{"/store/book/0/title", "/store/book/1/title"}},
		{"v2 slice", "$.store.book[1:].title", []string{"/store/book/1/title", "/store/book/2/title"}},
		{"v2 negative index", "$.store.book[-1].title", []string{"/store/book/2/title"}},
		{"v2 union", "$.store.book[0,2].title", []string{"/store/book/0/title", "/store/book/2/title"}},
		{"v2 recursive", "$..price", []string{"/store/book/0/price", "/store/book/1/price", "/store/book/2/price"}},
		{"v2 root", "$", []string{""}},
		{"v2 missing", "$.nope", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var s Selector
			if err := s.GetValues(doc(t, store), tc.path); err != nil {
				t.Fatal(err)
			}
			if got := paths(&s); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestPointerEscaping(t *testing.T) {
	var s Selector
	d := doc(t, `{"a/b":{"c~d":1}}`)
	if err := s.GetValues(d, `$["a/b"]["c~d"]`); err != nil {
		t.Fatal(err)
	}
	if got := paths(&s); !reflect.DeepEqual(got, []string{"/a~1b/c~0d"}) {
		t.Fatalf("got %v", got)
	}
}

func TestSyntaxErrors(t *testing.T) {
	for _, p := range []string{"$.", "$[", "$.a[", `$["x`, "$[?(@.a ==)]", "a.b", ".a", "", "store.book"} {
		var s Selector
		err := s.GetValues(doc(t, `{}`), p)
		if !errors.Is(err, ErrInvalidPath) || !IsSyntaxError(err) {
			t.Errorf("%q: got %v, want ErrInvalidPath", p, err)
		}
	}
}

func TestWildcardOnScalar(t *testing.T) {
	var s Selector
	err := s.GetValues(doc(t, `{"a":1}`), "$.a.*")
	if !errors.Is(err, ErrInvalidUseOfWildcard) || IsSyntaxError(err) {
		t.Fatalf("got %v", err)
	}
	// Inside a fan-out, a v2 scalar is just a dead branch.
	if err = s.GetValues(doc(t, `{"a":[1,{"b":2}]}`), "$.a[*].*"); err != nil || len(s.ResultSet()) != 1 {
		t.Fatalf("err=%v rs=%v", err, s.ResultSet())
	}
}

func TestSetUpdate(t *testing.T) {
	var s Selector
	d := doc(t, store)
	out, err := s.SetValues(d, "$.store.book[*].price", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := js(out.(map[string]any)["store"].(map[string]any)["book"]); got !=
		`[{"author":"x","price":1,"title":"A"},{"author":"y","price":1,"title":"B"},{"price":1,"title":"C"}]` {
		t.Fatal(got)
	}
	if s.HasInserts() || len(s.ResultSet()) != 3 {
		t.Fatalf("rs=%v inserts=%v", s.ResultSet(), s.InsertPaths())
	}
}

func TestSetUpdateCopiesValue(t *testing.T) {
	var s Selector
	nv := map[string]any{"k": []any{1.0}}
	out, err := s.SetValues(doc(t, `{"a":0,"b":0}`), "$.*", nv)
	if err != nil {
		t.Fatal(err)
	}
	m := out.(map[string]any)
	m["a"].(map[string]any)["k"].([]any)[0] = 99.0
	if m["b"].(map[string]any)["k"].([]any)[0] != 1.0 {
		t.Fatal("updates must not share storage")
	}
}

func TestSetRoot(t *testing.T) {
	var s Selector
	out, err := s.SetValues(doc(t, `{"a":1}`), "$", []any{1.0})
	if err != nil || js(out) != "[1]" {
		t.Fatalf("%v %v", js(out), err)
	}
}

func TestInsert(t *testing.T) {
	var s Selector
	out, err := s.SetValues(doc(t, `{"a":{"b":1}}`), "$.a.c", "new")
	if err != nil || js(out) != `{"a":{"b":1,"c":"new"}}` {
		t.Fatalf("%s %v", js(out), err)
	}
	if !reflect.DeepEqual(s.InsertPaths(), []string{"/a/c"}) || s.HasUpdates() {
		t.Fatalf("insert=%v rs=%v", s.InsertPaths(), s.ResultSet())
	}
	// Fan-out parents each receive the new key.
	out, err = s.SetValues(doc(t, `{"l":[{"x":1},{"x":2},{"y":3,"n":0}]}`), "$.l[*].n", 7)
	if err != nil || js(out) != `{"l":[{"n":7,"x":1},{"n":7,"x":2},{"n":7,"y":3}]}` {
		t.Fatalf("%s %v", js(out), err)
	}
	if s.InsertPathCount() != 2 {
		t.Fatalf("inserts=%v", s.InsertPaths())
	}
}

func TestInsertRules(t *testing.T) {
	var s Selector
	// New key is allowed only as the last child.
	d := doc(t, `{"a":{}}`)
	if _, err := s.SetValues(d, "$.a.b.c", 1); !errors.Is(err, ErrPathNotExist) {
		t.Fatalf("non-last: %v", err)
	}
	if js(d) != `{"a":{}}` {
		t.Fatal("document must be unchanged on failure")
	}
	// Not into a non-object.
	if _, err := s.SetValues(doc(t, `{"a":[1]}`), "$.a.k", 1); !errors.Is(err, ErrCannotInsertIntoNonObject) {
		t.Fatalf("non-object: %v", err)
	}
	// Never into / past the end of an array.
	if _, err := s.SetValues(doc(t, `{"a":[1]}`), "$.a[5]", 1); !errors.Is(err, ErrIndexOutOfBounds) {
		t.Fatalf("array: %v", err)
	}
	// No inserts under recursive descent.
	d = doc(t, `{"a":{"b":1}}`)
	if out, err := s.SetValues(d, "$..zz", 1); err != nil || js(out) != `{"a":{"b":1}}` {
		t.Fatalf("recursive: %s %v", js(out), err)
	}
	// v2 path matching nothing is a no-op success.
	if out, err := s.SetValues(doc(t, `{"a":[]}`), "$.a[*]", 1); err != nil || js(out) != `{"a":[]}` || !s.EmptyFanout() {
		t.Fatalf("empty: %s %v", js(out), err)
	}
}

func TestTwoStageSet(t *testing.T) {
	var s Selector
	d := doc(t, `{"a":1}`)
	if err := s.PrepareSetValues(d, "$.a"); err != nil {
		t.Fatal(err)
	}
	if js(d) != `{"a":1}` || !s.HasUpdates() {
		t.Fatal("prepare must not modify the document")
	}
	if s.MaxPathDepth() != 1 {
		t.Fatalf("depth=%d", s.MaxPathDepth())
	}
	out, err := s.Commit(2)
	if err != nil || js(out) != `{"a":2}` {
		t.Fatalf("%s %v", js(out), err)
	}

	d = doc(t, `{"a":1}`)
	if err := s.PrepareSetValues(d, "$.new"); err != nil {
		t.Fatal(err)
	}
	out, err = s.CommitInsertsOnly("v")
	if err != nil || js(out) != `{"a":1,"new":"v"}` {
		t.Fatalf("%s %v", js(out), err)
	}
}

func TestNestedUpdatesAncestorWins(t *testing.T) {
	var s Selector
	out, err := s.SetValues(doc(t, `{"a":{"a":{"a":1}}}`), "$..a", "X")
	if err != nil || js(out) != `{"a":"X"}` {
		t.Fatalf("%s %v", js(out), err)
	}
}

func TestDelete(t *testing.T) {
	var s Selector
	// Several array elements: highest index first so none shift.
	out, n, err := s.DeleteValues(doc(t, `{"a":[0,1,2,3,4]}`), "$.a[0,2,4]")
	if err != nil || n != 3 || js(out) != `{"a":[1,3]}` {
		t.Fatalf("%s n=%d %v", js(out), n, err)
	}
	out, n, err = s.DeleteValues(doc(t, store), "$.store.book[?(@.price>6)]")
	if err != nil || n != 2 || js(out.(map[string]any)["store"].(map[string]any)["book"]) != `[{"price":5,"title":"C"}]` {
		t.Fatalf("%s n=%d %v", js(out), n, err)
	}
	// Nested matches: child deleted before parent.
	out, n, err = s.DeleteValues(doc(t, `{"a":{"a":{"a":1}},"b":2}`), "$..a")
	if err != nil || js(out) != `{"b":2}` || n != 3 {
		t.Fatalf("%s n=%d %v", js(out), n, err)
	}
	// Root array deletion returns a new slice.
	out, n, err = s.DeleteValues(doc(t, `[1,2,3]`), "$[0]")
	if err != nil || js(out) != `[2,3]` || n != 1 {
		t.Fatalf("%s n=%d %v", js(out), n, err)
	}
	// The root cannot be deleted.
	out, n, err = s.DeleteValues(doc(t, `{"a":1}`), "$")
	if err != nil || n != 0 || js(out) != `{"a":1}` {
		t.Fatalf("%s n=%d %v", js(out), n, err)
	}
}

func TestDeleteNothing(t *testing.T) {
	var s Selector
	_, n, err := s.DeleteValues(doc(t, `{"a":1}`), "$.zz")
	if err != nil || n != 0 {
		t.Fatalf("want success with 0 deleted: n=%d err=%v", n, err)
	}
}

func TestSelectedAndUnique(t *testing.T) {
	var s Selector
	if err := s.GetValues(doc(t, `{"a":[1,2]}`), "$.a[0,0,1]"); err != nil {
		t.Fatal(err)
	}
	if got := js(s.SelectedValues()); got != "[1,2]" {
		t.Fatalf("got %s", got)
	}
	if len(s.UniqueResultSet()) != 2 {
		t.Fatal("unique")
	}
}
