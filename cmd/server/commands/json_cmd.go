package commands

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"time"

	"github.com/aymenhta/dice/internal/dsa"
	"github.com/aymenhta/dice/internal/selector"
	"github.com/aymenhta/dice/internal/store"
	"github.com/aymenhta/dice/internal/utils"
	"github.com/theory/jsonpath"
)

func (mc *RespCommandManager) cmdJSON_Set(db *store.Database, args [][]byte) error {
	key := utils.BStr(utils.CopyBytes(args[0]))
	path := utils.BStr(args[1])
	value := utils.CopyBytes(args[2])

	condition := dsa.None[string]()
	if len(args) == 4 {
		switch utils.BStr(utils.BytesToLower(args[3])) {
		case "nx":
			condition = dsa.Some("nx")
		case "xx":
			condition = dsa.Some("xx")
		default:
			return mc.WriteError(utils.ErrSyntaxError)
		}
	}

	e, ok := lives(db, key)
	if !ok {
		if path != "$" {
			return mc.WriteError(utils.ErrNewObjectsMustBeCreatedAtRoot)
		}

		if condition.IsSomeAnd(func(v string) bool { return v == "xx" }) {
			return mc.WriteNullString()
		}

		var doc any
		if err := json.Unmarshal(value, &doc); err != nil {
			return mc.WriteError(utils.ErrNotValidJson)
		}

		db.Set(key, store.NewJsonEntry(doc, dsa.None[time.Time]()))
		return mc.WriteOK()
	}

	jsonEntry, ok := e.AsJson()
	if !ok {
		return mc.WriteWrongTypeError()
	}

	// check conditions
	if condition.IsSome() {
		pathExists, err := utils.JsonPathExists(jsonEntry.Document, path)
		if err != nil {
			return mc.WriteError(err)
		}
		cond := condition.OrEmpty()
		if (cond == "nx" && pathExists) || (cond == "xx" && !pathExists) {
			return mc.WriteNullString()
		}
	}

	var doc any
	if err := json.Unmarshal(value, &doc); err != nil {
		return mc.WriteError(utils.ErrNotValidJson)
	}

	var s selector.Selector
	nowDoc, err := s.SetValues(jsonEntry.Document, path, doc)
	if err != nil {
		return mc.WriteError(err)
	}

	db.Lock()
	defer db.Unlock()
	jsonEntry.Document = nowDoc
	return mc.WriteOK()
}

func (mc *RespCommandManager) cmdJSON_Get(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	paths := make([]string, 0, len(args)-1)
	if len(args)-1 > 0 {
		for _, v := range args[1:] {
			paths = append(paths, utils.BStr(v))
		}
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteNullString()
	}

	jsonEntry, ok := e.AsJson()
	if !ok {
		return mc.WriteWrongTypeError()
	}

	if len(paths) == 0 {
		out, err := json.Marshal(jsonEntry.Document)
		if err != nil {
			return mc.WriteError(err)
		}

		return mc.WriteBytes(out)
	}

	if len(paths) == 0 {
		out, err := json.Marshal(jsonEntry.Document)
		if err != nil {
			return mc.WriteError(err)
		}

		return mc.WriteBytes(out)
	}

	if len(paths) == 1 {
		p, err := jsonpath.Parse(paths[0])
		if err != nil {
			return mc.WriteError(err)
		}

		nodes := slices.Collect(p.Select(jsonEntry.Document).All())
		out, err := json.Marshal(nodes)
		if err != nil {
			return mc.WriteError(err)
		}

		return mc.WriteBytes(out)
	}

	obj := make(map[string]any)
	for _, path := range paths {
		p, err := jsonpath.Parse(path)
		if err != nil {
			return mc.WriteError(err)
		}
		obj[path] = slices.Collect(p.Select(jsonEntry.Document).All())
	}

	out, err := json.Marshal(obj)
	if err != nil {
		return mc.WriteError(err)
	}

	return mc.WriteBytes(out)
}

func (mc *RespCommandManager) cmdJSON_Del(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := dsa.None[string]()
	if len(args) == 2 {
		path = dsa.Some(utils.BStr(args[1]))
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteInt64(0)
	}

	jsonEntry, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	if path.IsNoneOr(func(v string) bool { return v == "$" }) {
		// delete that entry
		db.Remove(key)
		return mc.WriteInt64(1)
	}

	var s selector.Selector
	doc, n, err := s.DeleteValues(jsonEntry.Document, path.OrEmpty())
	if err != nil {
		mc.WriteError(err)
	}

	// check if empty
	marshaledDoc, err := json.Marshal(doc)
	if err != nil {
		mc.WriteError(err)
	}
	switch utils.BStr(marshaledDoc) {
	case "{}", "[]", "":
		db.Remove(key)
		return mc.WriteInt(n)
	default:
		break
	}

	jsonEntry.Document = doc
	db.Update(key, e)
	return mc.WriteInt(n)
}

// FIXME: responses don't return in the expected order (golang maps, don't keep track of order)
func (mc *RespCommandManager) cmdJSON_Strlen(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := utils.BStr(args[1])

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteError(utils.ErrDocumentDoesNotExist)
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	p, err := jsonpath.Parse(path)
	if err != nil {
		mc.WriteError(err)
	}

	matches := slices.Collect(p.Select(jsonE.Document).All())
	if len(matches) == 0 {
		return mc.WriteEmptyArray()
	}

	mc.WriteArrayHeader(len(matches))
	for _, match := range matches {
		switch v := match.(type) {
		case string:
			mc.WriteInt(len(v))
		default:
			mc.WriteNullString()
		}
	}

	return mc.Werr()
}

func (mc *RespCommandManager) cmdJSON_Type(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := dsa.None[string]()
	if len(args) == 2 {
		path = dsa.Some(utils.BStr(args[1]))
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteError(utils.ErrDocumentDoesNotExist)
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	pathValue := path.OrElse("$")

	p, err := jsonpath.Parse(pathValue)
	if err != nil {
		mc.WriteError(err)
	}

	matches := slices.Collect(p.Select(jsonE.Document).All())
	if len(matches) == 0 {
		return mc.WriteString("null")
	}

	mc.WriteArrayHeader(len(matches))
	for _, match := range matches {
		switch v := match.(type) {
		case map[any]any, map[string]any:
			mc.WriteString("object")
		case []any:
			mc.WriteString("array")
		case string:
			mc.WriteString("string")
		case int, int32, int64, float32, float64:
			mc.WriteString("number")
		case bool:
			mc.WriteString("boolean")
		case nil:
			mc.WriteString("null")
		default:
			if reflect.ValueOf(v).Kind() == reflect.Map {
				mc.WriteString("object")
			} else {
				mc.WriteNullString()
			}
		}
	}

	return mc.Werr()
}

func (mc *RespCommandManager) cmdJSON_Toggle(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := dsa.None[string]()
	if len(args) == 2 {
		path = dsa.Some(utils.BStr(args[1]))
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteError(utils.ErrDocumentDoesNotExist)
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	pathValue := path.OrElse("$")
	var read selector.Selector
	if err := read.GetValues(jsonE.Document, pathValue); err != nil {
		return mc.WriteError(err)
	}

	doc := jsonE.Document
	out := make([]dsa.Option[int], 0)
	for _, vi := range read.ResultSet() { // vi.Path is a JSON Pointer, e.g. "/a"
		b, ok := vi.Value.(bool)
		if !ok {
			out = append(out, dsa.None[int]())
			continue // skip 1, null, "foo", [] and {}
		}

		var write selector.Selector
		var err error
		if doc, err = write.SetValues(doc, pointerToPath(vi.Path), !b); err != nil {
			return mc.WriteError(err)
		}

		if !b == true {
			out = append(out, dsa.Some(1))
		} else {
			out = append(out, dsa.Some(0))
		}
	}

	if doc != nil {
		db.Lock()
		jsonE.Document = doc
		db.Unlock()
	}

	mc.WriteArrayHeader(len(out))
	for _, v := range out {
		if v.IsNone() {
			mc.WriteNullString()
		} else {
			mc.WriteInt(v.OrEmpty())
		}
	}

	return mc.Werr()
}

func (mc *RespCommandManager) cmdJSON_StrAppend(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := utils.BStr(args[1])
	jsonStr := utils.CopyBytes(args[2])

	var rawSuffix any
	if err := json.Unmarshal(jsonStr, &rawSuffix); err != nil {
		fmt.Println("err is", err)
		return mc.WriteError(utils.ErrNotValidJson)
	}

	suffix, ok := rawSuffix.(string)
	if !ok {
		return mc.WriteError(errors.New("input must be a valid json string"))
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteError(utils.ErrDocumentDoesNotExist)
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	var read selector.Selector
	if err := read.GetValues(jsonE.Document, path); err != nil {
		return mc.WriteError(err)
	}

	doc := jsonE.Document
	out := make([]dsa.Option[int], 0)
	for _, vi := range read.ResultSet() {
		ogStr, ok := vi.Value.(string)
		if !ok {
			out = append(out, dsa.None[int]())
			continue
		}

		newVal := fmt.Sprintf("%s%s", ogStr, suffix)

		var write selector.Selector
		var err error
		if doc, err = write.SetValues(doc, pointerToPath(vi.Path), newVal); err != nil {
			return mc.WriteError(err)
		}

		out = append(out, dsa.Some(len(newVal)))
	}

	// update the document
	db.Lock()
	jsonE.Document = doc
	db.Unlock()

	mc.WriteArrayHeader(len(out))
	for _, v := range out {
		if v.IsNone() {
			mc.WriteNullString()
		} else {
			mc.WriteInt(v.OrEmpty())
		}
	}

	return mc.Werr()
}

func (mc *RespCommandManager) cmdJson_ArrLen(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := dsa.None[string]()
	if len(args) == 2 {
		path = dsa.Some(utils.BStr(args[1]))
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteNullString()
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	pathValue := path.OrElse("$")

	var read selector.Selector
	if err := read.GetValues(jsonE.Document, pathValue); err != nil {
		return mc.WriteError(err)
	}

	matches := read.ResultSet()
	mc.WriteArrayHeader(len(matches))
	for _, vi := range matches {
		arr, ok := vi.Value.([]any)
		if !ok {
			mc.WriteNullString()
			continue
		}

		mc.WriteInt(len(arr))
	}

	return mc.Werr()
}

func (mc *RespCommandManager) cmdJson_ArrAppend(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := utils.BStr(args[1])
	jsonVals := make([]any, 0, len(args)-2)
	for _, arg := range args[2:] {
		var parsed any
		if err := json.Unmarshal(utils.CopyBytes(arg), &parsed); err != nil {
			return mc.WriteError(utils.ErrNotValidJson)
		}

		jsonVals = append(jsonVals, parsed)
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteNullString()
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	doc := jsonE.Document
	var s selector.Selector
	doc, lengths, err := s.ArrAppend(doc, path, jsonVals...)
	if err != nil {
		mc.WriteError(err)
	}

	// update the document
	db.Lock()
	jsonE.Document = doc
	db.Unlock()

	mc.WriteArrayHeader(len(lengths))
	for _, v := range lengths {
		if v == -1 {
			mc.WriteNullString()
		} else {
			mc.WriteInt(v)
		}
	}
	return mc.Werr()
}

func (mc *RespCommandManager) cmdJson_ArrInsert(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := utils.BStr(args[1])
	index, err := utils.ParseInt64(args[2])
	if err != nil {
		mc.WriteError(err)
	}
	jsonVals := make([]any, 0, len(args)-3)
	for _, arg := range args[3:] {
		var parsed any
		if err := json.Unmarshal(utils.CopyBytes(arg), &parsed); err != nil {
			return mc.WriteError(utils.ErrNotValidJson)
		}

		jsonVals = append(jsonVals, parsed)
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteNullString()
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	doc := jsonE.Document
	var s selector.Selector
	doc, lengths, err := s.ArrInsert(doc, path, index, jsonVals...)
	if err != nil {
		mc.WriteError(err)
	}

	// update the document
	db.Lock()
	jsonE.Document = doc
	db.Unlock()

	mc.WriteArrayHeader(len(lengths))
	for _, v := range lengths {
		if v == -1 {
			mc.WriteNullString()
		} else {
			mc.WriteInt(v)
		}
	}
	return mc.Werr()
}

func (mc *RespCommandManager) cmdJson_ArrPop(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := dsa.None[string]()
	index := dsa.None[int64]()

	if len(args) >= 2 {
		path = dsa.Some(utils.BStr(args[1]))
	}

	if len(args) == 3 {
		n, err := utils.ParseInt64(args[2])
		if err != nil {
			mc.WriteError(err)
		}
		index = dsa.Some(n)
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteError(utils.ErrDocumentDoesNotExist)
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	var s selector.Selector
	doc, popped, err := s.ArrPop(jsonE.Document, path.OrElse("$"), index.OrElse(-1))
	if err != nil {
		mc.WriteError(err)
	}

	// update the document
	db.Lock()
	jsonE.Document = doc
	db.Unlock()

	out := make([]dsa.Option[[]byte], 0, len(popped))
	for _, v := range popped {
		if !v.OK {
			out = append(out, dsa.None[[]byte]())
		} else {
			b, err := json.Marshal(v.Value)
			if err != nil {
				return mc.WriteError(err)
			}
			out = append(out, dsa.Some(b))
		}
	}

	mc.WriteArrayHeader(len(out))
	for _, v := range out {
		if v.IsNone() {
			mc.WriteNullString()
		} else {
			mc.WriteBytes2(v.OrEmpty())
		}
	}
	return mc.Werr()
}

// unlike redis, scalar values are left untouched
func (mc *RespCommandManager) cmdJson_Clear(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := dsa.None[string]()
	if len(args) == 2 {
		path = dsa.Some(utils.BStr(args[1]))
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteError(utils.ErrDocumentDoesNotExist)
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	var s selector.Selector
	doc, n, err := s.ArrClear(jsonE.Document, path.OrElse("$"))
	if err != nil {
		mc.WriteError(err)
	}

	// update the document
	db.Lock()
	jsonE.Document = doc
	db.Unlock()

	return mc.WriteInt(n)
}

func (mc *RespCommandManager) cmdJson_ArrTrim(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := utils.BStr(args[1])
	start, err := utils.ParseInt64(args[2])
	if err != nil {
		mc.WriteError(err)
	}
	end, err := utils.ParseInt64(args[3])
	if err != nil {
		mc.WriteError(err)
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteError(utils.ErrDocumentDoesNotExist)
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	var s selector.Selector
	doc, lens, err := s.ArrTrim(jsonE.Document, path, start, end)
	if err != nil {
		mc.WriteError(err)
	}

	// update the document
	db.Lock()
	jsonE.Document = doc
	db.Unlock()

	mc.WriteArrayHeader(len(lens))
	for _, l := range lens {
		if l == -1 {
			mc.WriteNullString()
		} else {
			mc.WriteInt(l)
		}
	}

	return mc.Werr()
}

func (mc *RespCommandManager) cmdJson_ObjKeys(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := dsa.None[string]()
	if len(args) == 2 {
		path = dsa.Some(utils.BStr(args[1]))
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteNullString()
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	var read selector.Selector
	if err := read.GetValues(jsonE.Document, path.OrElse("$")); err != nil {
		return mc.WriteError(err)
	}

	matches := read.ResultSet()
	mc.WriteArrayHeader(len(matches))
	for _, vi := range matches {
		obj, ok := vi.Value.(map[string]any)
		if !ok {
			mc.WriteEmptyArray()
			continue
		}

		mc.WriteArrayString(slices.Collect(maps.Keys(obj)))
	}

	return mc.Werr()
}

func (mc *RespCommandManager) cmdJson_ObjLen(db *store.Database, args [][]byte) error {
	key := utils.BStr(args[0])
	path := dsa.None[string]()
	if len(args) == 2 {
		path = dsa.Some(utils.BStr(args[1]))
	}

	e, ok := lives(db, key)
	if !ok {
		return mc.WriteNullString()
	}

	jsonE, ok := e.AsJson()
	if !ok {
		mc.WriteWrongTypeError()
	}

	var read selector.Selector
	if err := read.GetValues(jsonE.Document, path.OrElse("$")); err != nil {
		return mc.WriteError(err)
	}

	matches := read.ResultSet()
	mc.WriteArrayHeader(len(matches))
	for _, vi := range matches {
		obj, ok := vi.Value.(map[string]any)
		if !ok {
			mc.WriteNullString()
			continue
		}

		mc.WriteInt(len(obj))
	}

	return mc.Werr()
}

func (mc *RespCommandManager) cmdJson_MGet(db *store.Database, args [][]byte) error {
	keys := make([]string, 0, len(args)-1)
	for i := 0; i < len(args)-1; i++ {
		keys = append(keys, utils.BStr(args[i]))
	}
	path := utils.BStr(args[len(args)-1])

	out := make([]dsa.Option[[]byte], 0, len(keys))
	for _, k := range keys {
		e, ok := lives(db, k)
		if !ok {
			out = append(out, dsa.None[[]byte]())
			continue
		}

		jsonE, ok := e.AsJson()
		if !ok {
			out = append(out, dsa.None[[]byte]())
			continue
		}

		var s selector.Selector
		if err := s.GetValues(jsonE.Document, path); err != nil {
			out = append(out, dsa.None[[]byte]())
			continue
		}

		result := make([]any, 0, len(s.ResultSet()))
		for _, vi := range s.ResultSet() {
			result = append(result, vi.Value)
		}

		b, err := json.Marshal(result)
		if err != nil {
			out = append(out, dsa.None[[]byte]())
			continue
		}

		out = append(out, dsa.Some(b))
	}

	mc.WriteArrayHeader(len(out))
	for _, o := range out {
		if o.IsNone() {
			mc.WriteNullString()
		} else {
			mc.WriteBytes2(o.OrEmpty())
		}
	}
	return mc.Werr()
}
