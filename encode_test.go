package hjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"reflect"
	"testing"
	"time"
)

func marshalUnmarshalExpected(
	t *testing.T,
	expectedHjson string,
	expectedDst,
	src,
	dst interface{},
) {
	buf, err := Marshal(src)
	if err != nil {
		t.Error(err)
	}
	if string(buf) != expectedHjson {
		t.Errorf("Expected:\n%s\nGot:\n%s\n\n", expectedHjson, string(buf))
	}

	decOpt := DefaultDecoderOptions()
	decOpt.DisallowUnknownFields = true
	err = UnmarshalWithOptions(buf, dst, decOpt)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(expectedDst, dst) {
		t.Errorf("Expected:\n%#v\nGot:\n%#v\n\n", expectedDst, dst)
	}
}

type TestStruct struct {
	A int
	B uint
	C string      `json:"S"`
	D string      `json:",omitempty"`
	E string      `json:"-"`
	F string      `json:"-,"`
	G string      `json:"H,omitempty"`
	J string      `json:"J,omitempty"`
	U int         `json:",omitempty"`
	V uint        `json:",omitempty"`
	W float32     `json:",omitempty"`
	X bool        `json:",omitempty"`
	Y []int       `json:",omitempty"`
	Z *TestStruct `json:",omitempty"`
}

func TestEncodeEmptyStruct(t *testing.T) {
	buf, err := Marshal(struct{}{})
	if err != nil {
		t.Error(err)
	}
	if string(buf) != "{}" {
		t.Error("Empty struct encoding error")
	}
}

func TestEncodeStruct(t *testing.T) {
	var output map[string]interface{}
	input := TestStruct{
		A: 1,
		B: 2,
		C: "foo",
		D: "bar",
		E: "baz",
		F: "qux",
		G: "thud",
		J: "<",
		U: 3,
		V: 4,
		W: 5.0,
		X: true,
		Y: []int{1, 2, 3},
		Z: &TestStruct{},
	}

	buf, err := Marshal(input)
	if err != nil {
		t.Error(err)
	}
	if !bytes.Contains(buf, []byte("J: <\n")) {
		t.Errorf("Missing 'J: <' in marshal output:\n%s", string(buf))
	}
	err = Unmarshal(buf, &output)
	if err != nil {
		t.Error(err)
	}
	checkKeyValue(t, output, "A", 1.0)
	checkKeyValue(t, output, "B", 2.0)
	checkKeyValue(t, output, "S", "foo")
	checkKeyValue(t, output, "D", "bar")
	checkKeyValue(t, output, "-", "qux")
	checkKeyValue(t, output, "H", "thud")
	checkMissing(t, output, "C")
	checkKeyValue(t, output, "J", "<")
	checkMissing(t, output, "E")
	checkMissing(t, output, "F")
	checkKeyValue(t, output, "U", 3.0)
	checkKeyValue(t, output, "V", 4.0)
	checkKeyValue(t, output, "W", 5.0)
	checkKeyValue(t, output, "X", true)
	checkKeyValue(t, output, "Y", []interface{}{1.0, 2.0, 3.0})
	checkKeyValue(t, output, "Z", map[string]interface{}{
		"A": 0.0,
		"B": 0.0,
		"S": "",
		"-": "",
	})
	input.D = ""
	input.G = ""
	input.U = 0
	input.V = 0
	input.W = 0.0
	input.X = false
	input.Y = nil
	input.Z = nil
	buf, err = Marshal(input)
	if err != nil {
		t.Error(err)
	}
	output = map[string]interface{}{}
	err = Unmarshal(buf, &output)
	if err != nil {
		t.Error(err)
	}
	checkKeyValue(t, output, "A", 1.0)
	checkKeyValue(t, output, "B", 2.0)
	checkMissing(t, output, "C")
	checkMissing(t, output, "D")
	checkMissing(t, output, "E")
	checkMissing(t, output, "G")
	checkMissing(t, output, "H")
	checkMissing(t, output, "U")
	checkMissing(t, output, "V")
	checkMissing(t, output, "W")
	checkMissing(t, output, "X")
	checkMissing(t, output, "Y")
	checkMissing(t, output, "Z")
}

func checkKeyValue(t *testing.T, m map[string]interface{}, key string, exp interface{}) {
	obs, ok := m[key]
	if !ok {
		t.Error("Missing key", key)
	}
	if !reflect.DeepEqual(exp, obs) {
		t.Errorf("%v != %v", exp, obs)
	}
}

func checkMissing(t *testing.T, m map[string]interface{}, key string) {
	_, ok := m[key]
	if ok {
		t.Error("Unexpected key", key)
	}
}

func TestAnonymousStruct1(t *testing.T) {
	type TestStruct2 struct {
		TestStruct
		Q int
	}

	ts2 := TestStruct2{
		Q: 4,
	}
	ts2.D = "ddd"

	ts3 := ts2

	marshalUnmarshalExpected(t, `{
  A: 0
  B: 0
  S: ""
  D: ddd
  -: ""
  Q: 4
}`, &ts3, &ts2, &TestStruct2{})
}

func TestAnonymousStruct2(t *testing.T) {
	type TestStruct2 struct {
		TestStruct `json:"subObj,omitempty"`
		Q          int
	}

	ts2 := TestStruct2{
		Q: 4,
	}
	ts2.D = "ddd"

	marshalUnmarshalExpected(t, `{
  subObj: {
    A: 0
    B: 0
    S: ""
    D: ddd
    -: ""
  }
  Q: 4
}`, &ts2, &ts2, &TestStruct2{})
}

func TestAnonymousStruct3(t *testing.T) {
	type S1 struct {
		someField string `json:"smFil"`
		Afi       int
		Bfi       int `json:"BFI"`
		Cfi       int
		Dfi       int `json:"Dfi"`
	}

	type S2 struct {
		OtherField int `json:",omitempty"`
		Afi        int
		Bfi        int
		Dfi        int
	}

	type s4 struct {
		YesIncluded bool
		OmittedBool bool `json:",omitempty"`
	}

	type S3 struct {
		S1
		S2
		s4
		Cfi int `json:"-"`
	}

	ts := S3{
		Cfi: 4,
	}
	ts.S1.Afi = 3
	ts.S2.Afi = 5
	ts.S1.Bfi = 7
	ts.S2.Bfi = 8
	ts.S1.Cfi = 9
	ts.S1.Dfi = 11
	ts.S2.Dfi = 22

	ts2 := ts
	ts2.S1.Afi = 0
	ts2.S2.Afi = 0
	ts2.S2.Dfi = 0
	ts2.Cfi = 0

	marshalUnmarshalExpected(t, `{
  BFI: 7
  Cfi: 9
  Dfi: 11
  Bfi: 8
  YesIncluded: false
}`, &ts2, &ts, &S3{})
}

func TestAnonymousStruct4(t *testing.T) {
	type S2 struct {
		S2Field int
	}
	type S1 struct {
		S2
		Anon struct {
			S2
			ReallyAnonymous int
		}
		S2a S2
		S2b S2
		S2c S2
	}

	marshalUnmarshalExpected(t, `{
  S2Field: 0
  Anon: {
    S2Field: 0
    ReallyAnonymous: 0
  }
  S2a: {
    S2Field: 0
  }
  S2b: {
    S2Field: 0
  }
  S2c: {
    S2Field: 0
  }
}`, &S1{}, &S1{}, &S1{})
}

func TestEmptyMapsAndSlices(t *testing.T) {
	type S2 struct {
		S2Field int
	}

	type S1 struct {
		MapNil        map[string]interface{}
		MapEmpty      map[string]interface{}
		IntSliceNil   []int
		IntSliceEmpty []int
		S2Pointer     *S2
	}
	ts := S1{
		MapEmpty:      map[string]interface{}{},
		IntSliceEmpty: []int{},
	}

	ts2 := map[string]interface{}{
		"MapNil":        map[string]interface{}{},
		"MapEmpty":      map[string]interface{}{},
		"IntSliceNil":   []interface{}{},
		"IntSliceEmpty": []interface{}{},
		"S2Pointer":     nil,
	}

	ds2 := map[string]interface{}{}

	marshalUnmarshalExpected(t, `{
  MapNil: {}
  MapEmpty: {}
  IntSliceNil: []
  IntSliceEmpty: []
  S2Pointer: null
}`, &ts2, &ts, &ds2)

	ts3 := map[string]interface{}{
		"MapNil":        ts.MapNil,
		"MapEmpty":      ts.MapEmpty,
		"IntSliceNil":   ts.IntSliceNil,
		"IntSliceEmpty": ts.IntSliceEmpty,
		"S2Pointer":     ts.S2Pointer,
	}
	ds3 := map[string]interface{}{}

	marshalUnmarshalExpected(t, `{
  IntSliceEmpty: []
  IntSliceNil: []
  MapEmpty: {}
  MapNil: {}
  S2Pointer: null
}`, &ts2, &ts3, &ds3)
}

func TestStructPointers(t *testing.T) {
	type S2 struct {
		S2Field int
	}

	type S1 struct {
		MapNil        map[string]interface{}
		MapEmpty      map[string]interface{}
		IntSliceNil   []int
		IntSliceEmpty []int
		S2Pointer     *S2
	}
	ts := S1{
		MapEmpty:      map[string]interface{}{},
		IntSliceEmpty: []int{},
	}

	ts2 := ts
	ts2.MapNil = map[string]interface{}{}
	ts2.IntSliceNil = []int{}

	marshalUnmarshalExpected(t, `{
  MapNil: {}
  MapEmpty: {}
  IntSliceNil: []
  IntSliceEmpty: []
  S2Pointer: null
}`, &ts2, &ts, &S1{})
}

type TestMarshalStruct struct {
	TestStruct
}

func (s TestMarshalStruct) MarshalJSON() ([]byte, error) {
	return []byte(`{
  "arr": [
    "foo",
		"bar"
	],
	"map": {
		"key1": 1,
		"key2": "B"
	}
}`), nil
}

type TestMarshalAlias TestMarshalStruct

func TestEncodeMarshalJSON(t *testing.T) {
	input := TestMarshalStruct{}
	expected1 := `{
  arr: [
    foo
    bar
  ]
  map: {
    key1: 1
    key2: B
  }
}`
	buf, err := Marshal(input)
	if err != nil {
		t.Error(err)
	}
	if string(buf) != expected1 {
		t.Errorf("Expected:\n%s\nGot:\n%s\n\n", expected1, string(buf))
	}

	buf, err = Marshal(&input)
	if err != nil {
		t.Error(err)
	}
	if string(buf) != expected1 {
		t.Errorf("Expected:\n%s\nGot:\n%s\n\n", expected1, string(buf))
	}

	inputAlias := TestMarshalAlias(input)
	buf, err = Marshal(inputAlias)
	if err != nil {
		t.Error(err)
	}
	if string(buf) == expected1 {
		t.Error("Used interface on underlying type, even though the alias type doesn't implement it.")
	}

	buf, err = Marshal(&inputAlias)
	if err != nil {
		t.Error(err)
	}
	if string(buf) == expected1 {
		t.Error("Used interface on underlying type, even though the alias type doesn't implement it.")
	}

	myMap := map[string]interface{}{
		"Zero": -0,
		"A":    "FirstField",
		"B":    TestMarshalStruct{},
		"C": struct {
			D    string
			Zero int
		}{
			D:    "struct field",
			Zero: -0,
		},
	}
	buf, err = Marshal(&myMap)
	if err != nil {
		t.Error(err)
	}
	expected2 := `{
  A: FirstField
  B: {
    arr: [
      foo
      bar
    ]
    map: {
      key1: 1
      key2: B
    }
  }
  C: {
    D: struct field
    Zero: 0
  }
  Zero: 0
}`
	if string(buf) != expected2 {
		t.Errorf("Expected:\n%s\nGot:\n%s\n\n", expected2, string(buf))
	}
}

type myNet net.IP

func TestEncodeMarshalText(t *testing.T) {
	input := net.ParseIP("127.0.0.1")
	buf, err := Marshal(input)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(buf, []byte(`127.0.0.1`)) {
		t.Errorf("Expected '127.0.0.1', got '%s'", string(buf))
	}

	buf, err = Marshal(&input)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(buf, []byte(`127.0.0.1`)) {
		t.Errorf("Expected '127.0.0.1', got '%s'", string(buf))
	}

	myInput := myNet(input)
	buf, err = Marshal(myInput)
	if err != nil {
		t.Error(err)
	}
	if reflect.DeepEqual(buf, []byte(`127.0.0.1`)) {
		t.Error("Used interface on underlying type, even though the alias type doesn't implement it.")
	}

	buf, err = Marshal(&myInput)
	if err != nil {
		t.Error(err)
	}
	if reflect.DeepEqual(buf, []byte(`127.0.0.1`)) {
		t.Error("Used interface on underlying type, even though the alias type doesn't implement it.")
	}
}

type marshallerStruct struct {
	A int
}

func (s marshallerStruct) MarshalText() ([]byte, error) {
	return []byte(fmt.Sprintf("key%d", s.A)), nil
}

func TestEncodeMarshalTextMapKey(t *testing.T) {
	input := map[marshallerStruct]int{
		marshallerStruct{1}: 11,
		marshallerStruct{2}: 22,
	}
	expectedUnmarshal := map[string]interface{}{
		"key1": 11.0,
		"key2": 22.0,
	}
	marshalUnmarshalExpected(t, `{
  key1: 11
  key2: 22
}`, &expectedUnmarshal, &input, &map[string]interface{}{})
}

type TestMarshalInt int

func (s TestMarshalInt) MarshalJSON() ([]byte, error) {
	return []byte(`"foobar"`), nil
}

func TestEncodeMarshalInt(t *testing.T) {
	var input TestMarshalInt
	buf, err := Marshal(input)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(buf, []byte(`foobar`)) {
		t.Errorf("Expected '\"foobar\"', got '%s'", string(buf))
	}
	buf, err = Marshal(&input)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(buf, []byte(`foobar`)) {
		t.Errorf("Expected '\"foobar\"', got '%s'", string(buf))
	}
}

func TestEncodeSliceOfPtrOfPtrOfString(t *testing.T) {
	s := "1"
	s1 := &s
	input := []**string{&s1}
	buf, err := Marshal(input)
	if err != nil {
		t.Error(err)
		return
	}
	if !reflect.DeepEqual(buf, []byte(`[
  "1"
]`)) {
		t.Error("Marshaler interface error")
	}
}

func TestNoRootBraces(t *testing.T) {
	input := struct {
		Foo string
	}{
		Foo: "Bar",
	}
	opt := DefaultOptions()
	opt.EmitRootBraces = false
	buf, err := MarshalWithOptions(input, opt)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(buf, []byte(`Foo: Bar`)) {
		t.Error("Encode struct with EmitRootBraces false")
	}

	theMap := map[string]interface{}{
		"Foo": "Bar",
	}
	buf, err = MarshalWithOptions(theMap, opt)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(buf, []byte(`Foo: Bar`)) {
		t.Error("Encode map with EmitRootBraces false")
	}
}

func TestBaseIndentation(t *testing.T) {
	input := struct {
		Foo string
	}{
		Foo: "Bar",
	}
	facit := []byte(`   {
     Foo: Bar
   }`)
	opt := DefaultOptions()
	opt.BaseIndentation = "   "
	buf, err := MarshalWithOptions(input, opt)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(buf, facit) {
		t.Error("Encode with BaseIndentation, comparison:\n", string(buf), "\n", string(facit))
	}
}

func TestQuoteAmbiguousStrings(t *testing.T) {
	theMap := map[string]interface{}{
		"One":   "1",
		"Null":  "null",
		"False": "false",
		// A number or keyword followed by other text is read back as a quoteless
		// string, so no quotes are needed.
		"Apple": "1 apple",
		"That":  "true that",
	}
	facit := []byte(`{
  Apple: 1 apple
  False: false
  Null: null
  One: 1
  That: true that
}`)
	opt := DefaultOptions()
	opt.QuoteAlways = false
	opt.QuoteAmbiguousStrings = false
	buf, err := MarshalWithOptions(theMap, opt)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(buf, facit) {
		t.Error("Encode with QuoteAmbiguousStrings false, comparison:\n", string(buf), "\n", string(facit))
	}
}

func marshalUnmarshal(t *testing.T, input string) {
	buf, err := Marshal(input)
	if err != nil {
		t.Error(err)
		return
	}
	var resultPlain string
	err = Unmarshal(buf, &resultPlain)
	if err != nil {
		t.Error(err)
		return
	}
	if resultPlain != input {
		t.Errorf("Expected: '%v'  Got: '%v'\n", []byte(input), []byte(resultPlain))
	}

	type tObj struct {
		F string
	}
	obj := tObj{
		F: input,
	}
	buf, err = Marshal(obj)
	if err != nil {
		t.Error(err)
		return
	}
	var out map[string]interface{}
	err = Unmarshal(buf, &out)
	if err != nil {
		t.Error(err)
		return
	}
	if out["F"] != input {
		t.Errorf("Expected: '%v'  Got: '%v'\n", []byte(input), []byte(out["F"].(string)))
	}
}

func TestMarshalUnmarshal(t *testing.T) {
	marshalUnmarshal(t, "0\r'")
	marshalUnmarshal(t, "0\r")
	marshalUnmarshal(t, "0\n'")
	marshalUnmarshal(t, "0\n")
	marshalUnmarshal(t, "\t0\na\tb\t")
	marshalUnmarshal(t, "\t0\n\tab")
	marshalUnmarshal(t, "0\r\n'")
	marshalUnmarshal(t, "0\r\n")
}

func TestMarshalKeywordFollowedByUnicodeSpace(t *testing.T) {
	// The decoder trims Unicode whitespace from a quoteless value, so a
	// keyword followed by such a space and then a punctuator or a comment
	// must be quoted.
	for _, input := range []string{
		"true\u00a0]",
		"false\u3000}",
		"null\u2000,",
		"true\u00a0# a",
		"null\u1680// a",
	} {
		value := map[string]interface{}{"F": input}
		buf, err := Marshal(value)
		if err != nil {
			t.Error(err)
			continue
		}
		var out map[string]interface{}
		err = Unmarshal(buf, &out)
		if err != nil {
			t.Errorf("Unmarshal of %q failed: %v", buf, err)
			continue
		}
		if !reflect.DeepEqual(out, value) {
			t.Errorf("Expected: %#v  Got: %#v", value, out)
		}
	}
}

func TestCircularReference(t *testing.T) {
	timeout := time.After(3 * time.Second)
	done := make(chan bool)
	go func() {
		type Node struct {
			Self *Node
		}
		var obj Node
		obj.Self = &obj
		_, err := Marshal(obj)
		if err == nil {
			t.Error("No error returned for circular reference")
		}
		done <- true
	}()

	select {
	case <-timeout:
		t.Error("The circular reference test is taking too long, is probably stuck in an infinite loop.")
	case <-done:
	}
}

func TestPrivateStructFields(t *testing.T) {
	obj := struct {
		somePrivateField string
	}{
		"TEST",
	}
	b, err := Marshal(obj)
	if err != nil {
		t.Error(err)
		return
	}
	if string(b) != "{}" {
		t.Errorf("Expected '{}', got '%s'", string(b))
	}
}

func TestMarshalDuplicateFields(t *testing.T) {
	type A struct {
		B int      `json:"rate"`
		C []string `json:"rate"`
	}

	a := A{
		B: 3,
		C: []string{"D", "E"},
	}

	buf, err := Marshal(&a)
	if err != nil {
		t.Error(err)
	}
	expected := `{}`
	if string(buf) != expected {
		t.Errorf("Expected:\n%s\n\nGot:\n%s\n", expected, string(buf))
	}

	var a2 A
	err = Unmarshal([]byte("rate: 5"), &a2)
	if err != nil {
		t.Error(err)
	}
	// json.Unmarshal will not write at all to fields with duplicate names.
	if !reflect.DeepEqual(a2, A{}) {
		t.Errorf("Expected empty struct")
	}

	type B struct {
		B int `json:"rate"`
	}
	var b B
	err = Unmarshal([]byte("rate: 5"), &b)
	if err != nil {
		t.Error(err)
	}
	if b.B != 5 {
		t.Errorf("Expected 5, got %d\n", b.B)
	}
}

func TestMarshalMapIntKey(t *testing.T) {
	m := map[int]bool{
		3: true,
	}
	buf, err := Marshal(m)
	if err != nil {
		t.Error(err)
	}
	expected := `{
  3: true
}`
	if string(buf) != expected {
		t.Errorf("Expected:\n%s\n\nGot:\n%s\n", expected, string(buf))
	}

	m2 := map[int]bool{}
	err = Unmarshal(buf, &m2)
	if err != nil {
		t.Error(err)
	}
	if !m2[3] {
		t.Errorf("Failed to unmarshal into map with int key")
	}
}

func TestMarshalFloatPrecision(t *testing.T) {
	type scale float32
	decimal := float32(0.1)
	small := scale(1.2e-10)
	wide := float64(decimal)
	// As a float64 this is 9.99999997e-7, below the limit for plain decimals,
	// but as a float32 it is not.
	limit := float32(1e-6)

	marshalUnmarshalExpected(t, "0.1", &decimal, decimal, new(float32))
	marshalUnmarshalExpected(t, "1.2e-10", &small, small, new(scale))
	marshalUnmarshalExpected(t, "0.10000000149011612", &wide, wide, new(float64))
	marshalUnmarshalExpected(t, "0.000001", &limit, limit, new(float32))
}

func TestMarshalJsonNumber(t *testing.T) {
	var n json.Number
	buf, err := Marshal(n)
	if err != nil {
		t.Error(err)
	}
	expected := `0`
	if string(buf) != expected {
		t.Errorf("Expected:\n%s\n\nGot:\n%s\n", expected, string(buf))
	}

	n = json.Number("3e5")
	buf, err = Marshal(n)
	if err != nil {
		t.Error(err)
	}
	expected = `3e5`
	if string(buf) != expected {
		t.Errorf("Expected:\n%s\n\nGot:\n%s\n", expected, string(buf))
	}
}

func TestStructComment(t *testing.T) {
	type foo struct {
		A string `json:"x" comment:"First comment"`
		B int32  `comment:"Second comment\nLook ma, new lines"`
		C string
		D int32
	}
	a := foo{A: "hi!", B: 3, C: "some text", D: 5}
	h, err := Marshal(a)
	if err != nil {
		t.Error(err)
	}
	expected := `{
  # First comment
  x: hi!

  # Second comment
  # Look ma, new lines
  B: 3

  C: some text
  D: 5
}`
	if string(h) != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s\n\n", expected, string(h))
	}

	opt := DefaultOptions()
	opt.Comments = false
	h, err = MarshalWithOptions(a, opt)
	if err != nil {
		t.Error(err)
	}
	expected = `{
  x: hi!
  B: 3
  C: some text
  D: 5
}`
	if string(h) != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s\n\n", expected, string(h))
	}
}

type pointerJSONMarshaler struct{ err error }

func (v *pointerJSONMarshaler) MarshalJSON() ([]byte, error) {
	return []byte(`"custom-json"`), v.err
}
func (v *pointerJSONMarshaler) MarshalText() ([]byte, error) {
	return []byte("should-not-use-text"), nil
}

type pointerTextMarshaler struct{ err error }

func (v *pointerTextMarshaler) MarshalText() ([]byte, error) {
	return []byte("custom-text"), v.err
}

func TestEncodePointerMarshalers(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value interface{}
		want  string
	}{
		{"json", &pointerJSONMarshaler{}, "custom-json"},
		{"text", &pointerTextMarshaler{}, "custom-text"},
		{"nil json", (*pointerJSONMarshaler)(nil), "null"},
		{"nil text", (*pointerTextMarshaler)(nil), "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Marshal(tc.value)
			if err != nil || string(got) != tc.want {
				t.Fatalf("got %s, error %v; want %s", got, err, tc.want)
			}
		})
	}
	// A typed interface can hold a nil pointer; it must not invoke its method.
	nilJSON := map[string]json.Marshaler{"value": (*pointerJSONMarshaler)(nil)}
	nilBuf, nilErr := Marshal(nilJSON)
	if nilErr != nil {
		t.Fatal(nilErr)
	}
	var nilDecoded map[string]interface{}
	if err := Unmarshal(nilBuf, &nilDecoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(nilDecoded, map[string]interface{}{"value": nil}) {
		t.Errorf("typed nil marshaler: %v", nilDecoded)
	}
	nested := map[string]interface{}{"json": &pointerJSONMarshaler{}, "text": &pointerTextMarshaler{}}
	buf, err := Marshal(nested)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]interface{}
	if err := Unmarshal(buf, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, map[string]interface{}{"json": "custom-json", "text": "custom-text"}) {
		t.Errorf("nested marshalers ignored: %v", decoded)
	}
}

func TestEncodePointerMarshalerErrors(t *testing.T) {
	want := errors.New("marshaler failed")
	for _, value := range []interface{}{&pointerJSONMarshaler{want}, &pointerTextMarshaler{want}} {
		if _, err := Marshal(value); err != want {
			t.Errorf("%T: got %v, want %v", value, err, want)
		}
	}
}

type nilNodeHolder struct {
	Meta *Node `json:"meta" comment:"A node."`
	A    int   `json:"a"`
}

func TestEncodeNilNode(t *testing.T) {
	// A nil pointer to a Node wraps nothing, so it is encoded as null, like a
	// Node that holds nothing, like a nil pointer of any other type and like
	// json.Marshal() does. These used to panic.
	for _, tc := range []struct {
		name  string
		value interface{}
		want  string
	}{
		{"root", (*Node)(nil), "null"},
		{"map value", map[string]interface{}{"a": (*Node)(nil), "b": 1}, "{\n  a: null\n  b: 1\n}"},
		{"typed map value", map[string]*Node{"k": nil}, "{\n  k: null\n}"},
		{"array element", []interface{}{(*Node)(nil), 2}, "[\n  null\n  2\n]"},
		{"struct field", nilNodeHolder{A: 3}, "{\n  # A node.\n  meta: null\n\n  a: 3\n}"},
		{"inside a node", &Node{Value: (*Node)(nil)}, "null"},
		{"inside a node value", Node{Value: map[string]interface{}{"x": (*Node)(nil)}}, "{\n  x: null\n}"},
		{"node holding nothing", &Node{}, "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Marshal(tc.value)
			if err != nil || string(got) != tc.want {
				t.Fatalf("got %s, error %v; want %s", got, err, tc.want)
			}
		})
	}

	// The base indentation is written in front of it, as for any other value.
	got, err := MarshalWithOptions((*Node)(nil), func() EncoderOptions {
		o := DefaultOptions()
		o.BaseIndentation = "    "
		return o
	}())
	if err != nil || string(got) != "    null" {
		t.Fatalf("got %s, error %v; want \"    null\"", got, err)
	}

	// A Node keeps the value it wraps, even when that is a nil pointer, so a
	// comment on the outer Node still has to be written.
	got, err = Marshal(Node{
		Value: (*Node)(nil),
		Cm:    Comments{Key: "# key comment"},
	})
	if err != nil || string(got) != "# key commentnull" {
		t.Fatalf("got %s, error %v; want \"# key commentnull\"", got, err)
	}
}

// Encoding a value that refers to itself has always been reported as an error,
// but a Node was an exception: it was handed to Node.MarshalJSON(), which
// passed it on to encoding/json, which begins looking for circular references
// from scratch on every call. A Node that referred to itself was therefore
// followed until the stack ran out, which no caller can recover from.
func TestEncodeNodeCircularReference(t *testing.T) {
	selfPointer := &Node{}
	selfPointer.Value = selfPointer

	selfValue := Node{}
	selfValue.Value = &selfValue

	first := &Node{}
	second := &Node{Value: first}
	first.Value = second

	inMap := &Node{}
	inMap.Value = map[string]interface{}{"self": inMap}

	for _, tc := range []struct {
		name  string
		value interface{}
	}{
		{"pointer to itself", selfPointer},
		{"value referring to itself", &selfValue},
		{"two nodes referring to each other", first},
		{"node referred to from a map", inMap},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Marshal(tc.value); err == nil {
				t.Error("Expected an error for a Node that refers to itself")
			}
		})
	}
}

func TestEncodeNodeMaxDepth(t *testing.T) {
	deep := func(wrap func(value interface{}) interface{}) interface{} {
		var value interface{} = 1
		for i := 0; i < maxNestingDepth*3; i++ {
			value = wrap(value)
		}
		return value
	}

	for _, tc := range []struct {
		name  string
		value interface{}
	}{
		{"nested nodes", deep(func(v interface{}) interface{} { return Node{Value: v} })},
		{"nested pointers to nodes", deep(func(v interface{}) interface{} { return &Node{Value: v} })},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Marshal(tc.value); err == nil {
				t.Errorf("Expected an error for a value nested deeper than %d",
					maxNestingDepth)
			}
		})
	}
}

// A Node, or pointer to a Node, that is found inside another Node is unpacked
// the same way a Node found anywhere else is: as the value it wraps, taking the
// comments of the outermost of them.
func TestEncodeNestedNode(t *testing.T) {
	inner := &Node{Value: 3}
	inner.Cm.Before = "# Inner\n"
	outer := &Node{Value: inner}
	outer.Cm.Before = "# Outer\n"

	for _, tc := range []struct {
		name     string
		value    interface{}
		expected string
	}{
		{"node in node", &Node{Value: Node{Value: 3}}, "3"},
		{"pointer in pointer to node", &Node{Value: &Node{Value: 3}}, "3"},
		{"node in map", map[string]interface{}{"a": &Node{Value: 3}}, "{\n  a: 3\n}"},
		{"node in slice", []interface{}{Node{Value: 3}}, "[\n  3\n]"},
		{"comments of the outermost node", outer, "# Outer\n3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := Marshal(tc.value)
			if err != nil || string(b) != tc.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s\nError: %v\n", tc.expected, b, err)
			}
		})
	}
}

func TestMarshalWithOptionsBracesSameLineFalse(t *testing.T) {
	data := map[string]interface{}{
		"foo": map[string]interface{}{
			"bar": 123,
		},
	}
	opts := DefaultOptions()
	opts.BracesSameLine = false
	b, err := MarshalWithOptions(data, opts)
	if err != nil {
		t.Fatalf("MarshalWithOptions failed: %v", err)
	}
	expected := "{\n  foo:\n  {\n    bar: 123\n  }\n}"
	if string(b) != expected {
		t.Errorf("Expected:\n%s\n\nGot:\n%s\n", expected, string(b))
	}
}

func TestMarshalNilPointerField(t *testing.T) {
	type innerStruct struct {
		Val int
	}
	type outerStruct struct {
		*innerStruct
		Name string
	}
	out := outerStruct{
		innerStruct: nil,
		Name:        "test",
	}
	b, err := Marshal(&out)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	expected := "{\n  Name: test\n}"
	if string(b) != expected {
		t.Errorf("Expected:\n%s\n\nGot:\n%s\n", expected, string(b))
	}
}

func TestQuoteAmbiguousStringsFalseKeepsTrailingText(t *testing.T) {
	opt := DefaultOptions()
	opt.QuoteAmbiguousStrings = false
	for _, value := range []string{
		"1,", "1}", "1]", "1 # c", "1 // c", "1 /* c */", "-2.5e3,x",
		"true,", "false]", "null}", "true # c", "null // c", "false /* c",
	} {
		for _, input := range []interface{}{
			[]interface{}{value, "x"},
			map[string]interface{}{"a": map[string]interface{}{"b": value, "c": "x"}},
		} {
			buf, err := MarshalWithOptions(input, opt)
			if err != nil {
				t.Fatal(err)
			}
			var output interface{}
			if err := Unmarshal(buf, &output); err != nil {
				t.Errorf("value %q: %v\n%s", value, err, buf)
				continue
			}
			if !reflect.DeepEqual(input, output) {
				t.Errorf("value %q: got %#v\n%s", value, output, buf)
			}
		}
	}
}

func TestQuoteAmbiguousStringsFalseQuotesOutOfFloat64Range(t *testing.T) {
	opt := DefaultOptions()
	opt.QuoteAmbiguousStrings = false
	for _, value := range []string{"1e400", "-1e400", "1e+400", "1E400", "1e309", "1.5e400"} {
		for _, input := range []interface{}{
			value,
			[]interface{}{value, "x"},
			map[string]interface{}{"a": value},
		} {
			buf, err := MarshalWithOptions(input, opt)
			if err != nil {
				t.Fatal(err)
			}
			var output interface{}
			if err := Unmarshal(buf, &output); err != nil {
				t.Errorf("value %q: %v\n%s", value, err, buf)
				continue
			}
			if !reflect.DeepEqual(input, output) {
				t.Errorf("value %q: got %#v\n%s", value, output, buf)
			}
		}
	}
	// Numbers inside the float64 range are still written bare when the option is off.
	for _, value := range []string{"1", "-2.5e3", "1e308"} {
		buf, err := MarshalWithOptions(value, opt)
		if err != nil {
			t.Fatal(err)
		}
		if string(buf) != value {
			t.Errorf("value %q: got %q, want it unquoted", value, buf)
		}
	}
}
