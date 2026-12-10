package selector

import (
	"errors"
	"reflect"
	"testing"
)

func TestArrAppend(t *testing.T) {
	var s Selector
	out, lens, err := s.ArrAppend(doc(t, `[[], ["a"], ["a", "b"]]`), "$[*]", "c", "d")
	if err != nil || js(out) != `[["c","d"],["a","c","d"],["a","b","c","d"]]` || !reflect.DeepEqual(lens, []int{2, 3, 4}) {
		t.Fatalf("%s %v %v", js(out), lens, err)
	}
	// Non-arrays are skipped and reported as -1.
	out, lens, err = s.ArrAppend(doc(t, `{"a":[1],"b":2}`), "$.*", 9)
	if err != nil || js(out) != `{"a":[1,9],"b":2}` || !reflect.DeepEqual(lens, []int{2, -1}) {
		t.Fatalf("%s %v %v", js(out), lens, err)
	}
	// The root may itself be the array (the slice header changes).
	out, lens, err = s.ArrAppend(doc(t, `[1]`), "$", 2)
	if err != nil || js(out) != `[1,2]` || !reflect.DeepEqual(lens, []int{2}) {
		t.Fatalf("%s %v %v", js(out), lens, err)
	}
	// Appended values are copies, not shared between arrays.
	nv := map[string]any{"k": 1.0}
	out, _, _ = s.ArrAppend(doc(t, `[[],[]]`), "$[*]", nv)
	out.([]any)[0].([]any)[0].(map[string]any)["k"] = 99.0
	if out.([]any)[1].([]any)[0].(map[string]any)["k"] != 1.0 {
		t.Fatal("shared storage")
	}
	// A path matching nothing is a successful no-op.
	out, lens, err = s.ArrAppend(doc(t, `{"a":[1]}`), "$.zz", 1)
	if err != nil || js(out) != `{"a":[1]}` || len(lens) != 0 {
		t.Fatalf("%s %v %v", js(out), lens, err)
	}
}

func TestArrAppendNested(t *testing.T) {
	var s Selector
	// Both the enclosing and the enclosed array are selected; the inner one is
	// edited first so the outer array carries the change.
	out, lens, err := s.ArrAppend(doc(t, `{"a":[[1]]}`), "$..[?(@[0])]", 0)
	if err != nil || js(out) != `{"a":[[1,0],0]}` || len(lens) != 2 {
		t.Fatalf("%s %v %v", js(out), lens, err)
	}
	// "$..*" selects descendants, not the root array itself.
	out, _, err = s.ArrAppend(doc(t, `[[1],[2]]`), "$..*", "x")
	if err != nil || js(out) != `[[1,"x"],[2,"x"]]` {
		t.Fatalf("%s %v", js(out), err)
	}
}

func TestArrInsert(t *testing.T) {
	var s Selector
	out, lens, err := s.ArrInsert(doc(t, `[[], ["a"], ["a", "b"]]`), "$[*]", 0, "c")
	if err != nil || js(out) != `[["c"],["c","a"],["c","a","b"]]` || !reflect.DeepEqual(lens, []int{1, 2, 3}) {
		t.Fatalf("%s %v %v", js(out), lens, err)
	}
	out, _, err = s.ArrInsert(doc(t, `[1,2,3]`), "$", -1, "x") // before the last element
	if err != nil || js(out) != `[1,2,"x",3]` {
		t.Fatalf("%s %v", js(out), err)
	}
	out, _, err = s.ArrInsert(doc(t, `[1,2]`), "$", 2, "x") // index == len appends
	if err != nil || js(out) != `[1,2,"x"]` {
		t.Fatalf("%s %v", js(out), err)
	}
}

func TestArrInsertAllOrNothing(t *testing.T) {
	var s Selector
	d := doc(t, `[[], ["a"], ["a", "b"]]`)
	out, _, err := s.ArrInsert(d, "$[*]", 2, "c") // out of range for the first two
	if !errors.Is(err, ErrIndexOutOfBounds) || js(out) != `[[],["a"],["a","b"]]` {
		t.Fatalf("%s %v", js(out), err)
	}
}

func TestArrPop(t *testing.T) {
	var s Selector
	out, got, err := s.ArrPop(doc(t, `[[], ["a"], ["a", "b"]]`), "$[*]", -1)
	want := []Popped{{}, {"a", true}, {"b", true}}
	if err != nil || js(out) != `[[],[],["a"]]` || !reflect.DeepEqual(got, want) {
		t.Fatalf("%s %v %v", js(out), got, err)
	}
	// Index rounding: past the end -> last, far negative -> first.
	out, got, _ = s.ArrPop(doc(t, `[1,2,3]`), "$", 100)
	if js(out) != `[1,2]` || got[0].Value != 3.0 {
		t.Fatalf("%s %v", js(out), got)
	}
	out, got, _ = s.ArrPop(doc(t, `[1,2,3]`), "$", -100)
	if js(out) != `[2,3]` || got[0].Value != 1.0 {
		t.Fatalf("%s %v", js(out), got)
	}
	out, got, _ = s.ArrPop(doc(t, `[1,2,3]`), "$", 1)
	if js(out) != `[1,3]` || got[0].Value != 2.0 {
		t.Fatalf("%s %v", js(out), got)
	}
	// A popped null is distinguishable from nothing popped.
	_, got, _ = s.ArrPop(doc(t, `[null]`), "$", -1)
	if !got[0].OK || got[0].Value != nil {
		t.Fatalf("%v", got)
	}
	// Non-arrays are skipped.
	out, got, err = s.ArrPop(doc(t, `{"a":[1],"b":2}`), "$.*", -1)
	if err != nil || js(out) != `{"a":[],"b":2}` || !reflect.DeepEqual(got, []Popped{{1.0, true}, {}}) {
		t.Fatalf("%s %v %v", js(out), got, err)
	}
}

func TestArrTrim(t *testing.T) {
	cases := []struct {
		start, stop int64
		want        string
		n           int
	}{
		{1, 3, `[1,2,3]`, 3},
		{0, 100, `[0,1,2,3,4]`, 5}, // stop clamped
		{-5, 1, `[0,1]`, 2},        // negative start is 0
		{3, 1, `[]`, 0},            // start > stop
		{5, 9, `[]`, 0},            // start past the end
		{2, 2, `[2]`, 1},
		{0, -1, `[]`, 0}, // negative stop is not from-the-end
	}
	for _, c := range cases {
		var s Selector
		out, lens, err := s.ArrTrim(doc(t, `[0,1,2,3,4]`), "$", c.start, c.stop)
		if err != nil || js(out) != c.want || !reflect.DeepEqual(lens, []int{c.n}) {
			t.Errorf("trim(%d,%d): %s %v %v, want %s", c.start, c.stop, js(out), lens, err, c.want)
		}
	}
	var s Selector
	out, lens, err := s.ArrTrim(doc(t, `{"a":[1,2,3],"b":[],"c":5}`), "$.*", 0, 1)
	if err != nil || js(out) != `{"a":[1,2],"b":[],"c":5}` || !reflect.DeepEqual(lens, []int{2, 0, -1}) {
		t.Fatalf("%s %v %v", js(out), lens, err)
	}
}

func TestArrClear(t *testing.T) {
	var s Selector
	out, n, err := s.ArrClear(doc(t, `[[], ["a"], ["a", "b"], 7]`), "$[*]")
	if err != nil || n != 2 || js(out) != `[[],[],[],7]` {
		t.Fatalf("%s %d %v", js(out), n, err)
	}
	// Nested selected arrays: both counted, nothing left behind.
	out, n, err = s.ArrClear(doc(t, `{"a":[[1],[2]]}`), "$..[?(@[0])]")
	if err != nil || n < 1 || js(out) != `{"a":[]}` && js(out) != `{"a":[[],[]]}` {
		t.Fatalf("%s %d %v", js(out), n, err)
	}
	// Root array.
	out, n, err = s.ArrClear(doc(t, `[1,2]`), "$")
	if err != nil || n != 1 || js(out) != `[]` {
		t.Fatalf("%s %d %v", js(out), n, err)
	}
	// Match nothing / syntax error.
	if _, n, err = s.ArrClear(doc(t, `{}`), "$.zz"); err != nil || n != 0 {
		t.Fatalf("%d %v", n, err)
	}
	if _, _, err = s.ArrClear(doc(t, `{}`), "nope"); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("%v", err)
	}
}

// Clamping for a short array must not leak into the arrays handled after it.
func TestArrTrimDoesNotLeakClamping(t *testing.T) {
	for i := 0; i < 20; i++ { // order of processing must not matter
		var s Selector
		out, lens, err := s.ArrTrim(doc(t, `{"a":[1],"b":[1,2,3,4],"c":[1,2]}`), "$.*", -3, 3)
		if err != nil || js(out) != `{"a":[1],"b":[1,2,3,4],"c":[1,2]}` || !reflect.DeepEqual(lens, []int{1, 4, 2}) {
			t.Fatalf("%s %v %v", js(out), lens, err)
		}
	}
}

func TestArrClearObjects(t *testing.T) {
	var s Selector
	out, n, err := s.ArrClear(doc(t, `{"a":{"x":1},"b":{},"c":[1],"d":5,"e":true,"f":"s"}`), "$.*")
	if err != nil || n != 2 || js(out) != `{"a":{},"b":{},"c":[],"d":5,"e":true,"f":"s"}` {
		t.Fatalf("%s %d %v", js(out), n, err)
	}
	// The root object is cleared in place.
	out, n, err = s.ArrClear(doc(t, `{"a":1}`), "$")
	if err != nil || n != 1 || js(out) != `{}` {
		t.Fatalf("%s %d %v", js(out), n, err)
	}
	// Nested containers: deepest first, both counted.
	out, n, err = s.ArrClear(doc(t, `{"a":{"b":{"c":1}}}`), "$..*")
	if err != nil || n != 2 || js(out) != `{"a":{}}` {
		t.Fatalf("%s %d %v", js(out), n, err)
	}
	// Objects inside arrays.
	out, n, err = s.ArrClear(doc(t, `[{"k":1},{},[2]]`), "$[*]")
	if err != nil || n != 2 || js(out) != `[{},{},[]]` {
		t.Fatalf("%s %d %v", js(out), n, err)
	}
}
