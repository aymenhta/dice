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
