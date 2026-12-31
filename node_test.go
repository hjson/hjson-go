package hjson

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func compareStrings(t *testing.T, bOut []byte, txtExpected string) {
	if string(bOut) != txtExpected {
		t.Errorf("Expected:\n%s\n\nGot:\n%s\n\n", txtExpected, string(bOut))
	}
}

func verifyNodeContent(t *testing.T, node *Node, txtExpected string) {
	opt := DefaultOptions()
	opt.EmitRootBraces = false
	bOut, err := MarshalWithOptions(node, opt)
	if err != nil {
		t.Error(err)
	}

	compareStrings(t, bOut, txtExpected)
}

func TestNode1(t *testing.T) {
	txt := `b: 1
a: 2`

	var node *Node
	err := Unmarshal([]byte(txt), &node)
	if err != nil {
		t.Error(err)
	}

	verifyNodeContent(t, node, txt)
}

func TestNode2(t *testing.T) {
	txt := `# comment before
b: 1  # comment after
// Comment B4
a: 2
/* Last comment */`

	var node *Node
	err := Unmarshal([]byte(txt), &node)
	if err != nil {
		t.Error(err)
	}

	if node.Len() != 2 {
		t.Errorf("Unexpected map length: %v", node.Len())
	}

	aVal, ok, err := node.AtKey("a")
	if err != nil {
		t.Error(err)
	}
	// The value will be a float64 even though it was written without decimals.
	if aVal != 2.0 {
		t.Errorf("Unexpected value for key 'a': %v", aVal)
	} else if !ok {
		t.Errorf("node.AtKey('a') returned false")
	}

	bKey, bVal, err := node.AtIndex(0)
	if err != nil {
		t.Error(err)
	}
	if bKey != "b" {
		t.Errorf("Expected key 'b', got: %v", bKey)
	}
	// The value will be a float64 even though it was written without decimals.
	if bVal != 1.0 {
		t.Errorf("Unexpected value for key 'b': %v", bVal)
	}

	verifyNodeContent(t, node, txt)

	opt := DefaultOptions()
	opt.Comments = false
	bOut, err := MarshalWithOptions(node, opt)
	if err != nil {
		t.Error(err)
	}

	compareStrings(t, bOut, `{
  b: 1
  a: 2
}`)

	bOut, err = json.Marshal(node)
	if err != nil {
		t.Error(err)
	}

	compareStrings(t, bOut, `{"b":1,"a":2}`)

	intLen := node.Value.(*OrderedMap).Map["b"].(*Node).Len()
	if intLen != 0 {
		t.Errorf("Unexpected int length: %v", intLen)
	}

	node.SetIndex(0, 3)

	verifyNodeContent(t, node, `# comment before
b: 3  # comment after
// Comment B4
a: 2
/* Last comment */`)

	oldVal, found, err := node.SetKey("b", "abcdef")
	if err != nil {
		t.Error(err)
	}
	if !found {
		t.Errorf("Should have returned true, the key should already exist.")
	}
	if oldVal != 3 {
		t.Errorf("Expected old value 3, got: '%v'", oldVal)
	}

	verifyNodeContent(t, node, `# comment before
b: "abcdef"  # comment after
// Comment B4
a: 2
/* Last comment */`)

	strLen := node.Value.(*OrderedMap).Map["b"].(*Node).Len()
	if strLen != 6 {
		t.Errorf("Unexpected string length: %v", strLen)
	}

	node.Value.(*OrderedMap).Map["b"] = "xyz"

	verifyNodeContent(t, node, `b: xyz
// Comment B4
a: 2
/* Last comment */`)
}

func TestNode3(t *testing.T) {
	txt := `# comment before
[
# after [
  1  # comment after
  // Comment B4
  2
    # COmment After
]
/* Last comment */`

	var node *Node
	Unmarshal([]byte(txt), &node)

	if node.Len() != 2 {
		t.Errorf("Unexpected slice length: %v", node.Len())
	}

	firstKey, firstVal, err := node.AtIndex(0)
	if err != nil {
		t.Error(err)
	}
	if firstKey != "" {
		t.Errorf("Expected empty key, got: %v", firstKey)
	}
	// The value will be a float64 even though it was written without decimals.
	if firstVal != 1.0 {
		t.Errorf("Unexpected value for index 0: %v", firstVal)
	}

	verifyNodeContent(t, node, txt)

	opt := DefaultOptions()
	opt.Comments = false
	bOut, err := MarshalWithOptions(node, opt)
	if err != nil {
		t.Error(err)
	}

	compareStrings(t, bOut, `[
  1
  2
]`)

	bOut, err = json.Marshal(node)
	if err != nil {
		t.Error(err)
	}

	compareStrings(t, bOut, `[1,2]`)

	intLen := node.Value.([]interface{})[1].(*Node).Len()
	if intLen != 0 {
		t.Errorf("Unexpected int length: %v", intLen)
	}

	key, oldVal, err := node.SetIndex(1, "abcdef")
	if err != nil {
		t.Error(err)
	}
	if key != "" {
		t.Errorf("Expected empty key, got: '%v'", key)
	}
	if oldVal != 2.0 {
		t.Errorf("Expected old value 2.0, got: '%v'", oldVal)
	}

	verifyNodeContent(t, node, `# comment before
[
# after [
  1  # comment after
  // Comment B4
  abcdef
    # COmment After
]
/* Last comment */`)

	strLen := node.Value.([]interface{})[1].(*Node).Len()
	if strLen != 6 {
		t.Errorf("Unexpected string length: %v", strLen)
	}

	node.Value.([]interface{})[0] = "xyz"

	verifyNodeContent(t, node, `# comment before
[
  xyz
  // Comment B4
  abcdef
    # COmment After
]
/* Last comment */`)
}

func TestNode4(t *testing.T) {
	txt := `# comment before
b: /* key comment */ {
  sub1: 1  # comment after
} # cm after obj
// Comment B4
a: 2
/* Last comment */`

	var node *Node
	err := Unmarshal([]byte(txt), &node)
	if err != nil {
		t.Error(err)
	}

	verifyNodeContent(t, node, txt)

	sub1Val, ok, err := node.NK("b").AtKey("sub1")
	if err != nil {
		t.Error(err)
	}
	// The value will be a float64 even though it was written without decimals.
	if sub1Val != 1.0 {
		t.Errorf("Unexpected value for sub1: %v", sub1Val)
	} else if !ok {
		t.Errorf("AtKey('sub1') returned false")
	}

	_, ok, err = node.NK("Z").AtKey("sub2")
	if err != nil {
		t.Error(err)
	}
	if ok {
		t.Errorf("Should have returned false when calling AtKey() on nil")
	}

	_, _, err = node.NK("Z").SetKey("sub2", 3)
	if err == nil {
		t.Errorf("Should have returned an error calling SetKey() on nil")
	}

	_, found, err := node.NKC("Z").SetKey("sub2", 3)
	if err != nil {
		t.Error(err)
	}
	if found {
		t.Errorf("Should have returned false, the key should not already exist.")
	}

	oldVal, found, err := node.NKC("Z").SetKey("sub2", 4)
	if err != nil {
		t.Error(err)
	}
	if !found {
		t.Errorf("Should have returned true, the key should already exist.")
	}
	if oldVal != 3 {
		t.Errorf("Expected old value 3, got: '%v'", oldVal)
	}

	_, found, err = node.NKC("X").NKC("Y").SetKey("sub3", 5)
	if err != nil {
		t.Error(err)
	}
	if found {
		t.Errorf("Should have returned false, the key should not already exist.")
	}

	verifyNodeContent(t, node, `# comment before
b: /* key comment */ {
  sub1: 1  # comment after
} # cm after obj
// Comment B4
a: 2
Z: {
  sub2: 4
}
X: {
  Y: {
    sub3: 5
  }
}
/* Last comment */`)
}

func TestDisallowDuplicateKeys(t *testing.T) {
	txt := `a: 1
a: 2
b: 3
c: 4
b: 5`

	var node *Node
	err := Unmarshal([]byte(txt), &node)
	if err != nil {
		t.Error(err)
	}

	verifyNodeContent(t, node, `a: 2
b: 5
c: 4`)

	decOpt := DefaultDecoderOptions()
	decOpt.DisallowDuplicateKeys = true
	err = UnmarshalWithOptions([]byte(txt), &node, decOpt)
	if err == nil {
		t.Errorf("Should have returned error because of duplicate keys.")
	}
}

func TestWhitespaceAsComments(t *testing.T) {
	txt := `

a: 2
   b: 3

`

	var node *Node
	err := Unmarshal([]byte(txt), &node)
	if err != nil {
		t.Error(err)
	}

	verifyNodeContent(t, node, txt)

	decOpt := DefaultDecoderOptions()
	decOpt.WhitespaceAsComments = false
	err = UnmarshalWithOptions([]byte(txt), &node, decOpt)
	if err != nil {
		t.Error(err)
	}

	verifyNodeContent(t, node, `a: 2
b: 3`)
}

func TestDeclareNodeMap(t *testing.T) {
	var node Node

	node2 := node.NK("a")
	if node2 != nil {
		t.Errorf("node.NK() created a node")
	}

	_, found, err := node.NKC("a").NKC("aa").NKC("aaa").SetKey("aaaa", "a string")
	if err != nil {
		t.Error(err)
	}
	if found {
		t.Errorf("Should have returned false, the key should not already exist.")
	}
	_, found, err = node.SetKey("b", 2)
	if err != nil {
		t.Error(err)
	}
	if found {
		t.Errorf("Should have returned false, the key should not already exist.")
	}
	key, oldVal, err := node.SetIndex(1, 3.0)
	if err != nil {
		t.Error(err)
	}
	if key != "b" {
		t.Errorf("Expected key 'b', got: '%v'", key)
	}
	if oldVal != 2 {
		t.Errorf("Expected old value 2, got: '%v'", oldVal)
	}

	verifyNodeContent(t, &node, `a: {
  aa: {
    aaa: {
      aaaa: a string
    }
  }
}
b: 3`)

	err = node.Append(4)
	if err == nil {
		t.Errorf("Should have returned error when trying to append to a map")
	}
}

func TestDeclareNodeSlice(t *testing.T) {
	var node Node

	node2 := node.NI(0)
	if node2 != nil {
		t.Errorf("node.NI() created a node")
	}

	err := node.Append(13)
	if err != nil {
		t.Error(err)
	}
	err = node.Append("b")
	if err != nil {
		t.Error(err)
	}
	key, oldVal, err := node.SetIndex(1, false)
	if err != nil {
		t.Error(err)
	}
	if key != "" {
		t.Errorf("Expected empty key, got: '%v'", key)
	}
	if oldVal != "b" {
		t.Errorf("Expected old value 'b', got: '%v'", oldVal)
	}

	verifyNodeContent(t, &node, `[
  13
  false
]`)

	node2 = node.NKC("sub")
	if node2 != nil {
		t.Errorf("Should not have been able to create a node by key in a slice")
	}

	_, _, err = node.SetKey("a", 4)
	if err == nil {
		t.Errorf("Should have returned error when trying to set by key on a slice")
	}
}

func TestNodeNoPointer(t *testing.T) {
	txt := `setting1: null  # nada
setting2: true  // yes`

	var node Node
	err := Unmarshal([]byte(txt), &node)
	if err != nil {
		t.Error(err)
	}
	oldVal, found, err := node.SetKey("setting1", 3)
	if err != nil {
		t.Error(err)
	}
	if !found {
		t.Errorf("Should have returned true, the key should already exist")
	}
	if oldVal != nil {
		t.Errorf("Expected old value nil, got: '%v'", oldVal)
	}
	output, err := Marshal(node)
	if err != nil {
		t.Error(err)
	}

	compareStrings(t, output, `{
  setting1: 3  # nada
  setting2: true  // yes
}`)
}

func TestNodeOrderedMapInsertDelete(t *testing.T) {
	txt := `a: 1
b: 2`

	var node Node
	err := Unmarshal([]byte(txt), &node)
	if err != nil {
		t.Error(err)
	}

	key, val, err := node.DeleteIndex(0)
	if err != nil {
		t.Error(err)
	}
	if key != "a" {
		t.Errorf("Expected key 'a', got: '%v'", key)
	}
	if val != 1.0 {
		t.Errorf("Expected old value 1.0, got: '%#v'", val)
	}

	_, found, err := node.Insert(1, key, val)
	if err != nil {
		t.Error(err)
	}
	if found {
		t.Errorf("Found key '%v' that should not have been found", key)
	}

	val, found, err = node.DeleteKey("a")
	if err != nil {
		t.Error(err)
	}
	if !found {
		t.Errorf("Expected to find key 'a' but did not")
	}
	if val != 1.0 {
		t.Errorf("Expected deleted value 1.0, got: '%#v'", val)
	}

	_, found, err = node.Insert(0, "c", 3)
	if err != nil {
		t.Error(err)
	}
	if found {
		t.Error("Found key c that should not have been found")
	}

	verifyNodeContent(t, &node, `c: 3
b: 2`)
}

func TestNodeSliceInsertDelete(t *testing.T) {
	txt := `[
  1
  2
]`

	var node Node
	err := Unmarshal([]byte(txt), &node)
	if err != nil {
		t.Error(err)
	}

	key, val, err := node.DeleteIndex(0)
	if err != nil {
		t.Error(err)
	}
	if key != "" {
		t.Errorf("Expected empty key, got: '%v'", key)
	}
	if val != 1.0 {
		t.Errorf("Expected old value 1.0, got: '%#v'", val)
	}

	_, found, err := node.Insert(1, key, val)
	if err != nil {
		t.Error(err)
	}
	if found {
		t.Errorf("Found key '%v' that should not have been found", key)
	}

	_, found, err = node.Insert(0, "c", 3)
	if err != nil {
		t.Error(err)
	}
	if found {
		t.Error("Found key c that should not have been found")
	}

	// The value '2' has a line break as Cm.After
	verifyNodeContent(t, &node, `[
  3
  2
  1
]`)
}

func TestNodeInsertExistingKey(t *testing.T) {
	txt := `a: 1 // after a
b: 2`

	unmarshal := func(t *testing.T) *Node {
		t.Helper()
		var node Node
		if err := Unmarshal([]byte(txt), &node); err != nil {
			t.Fatal(err)
		}
		return &node
	}

	// Inserting a key that is already there keeps its place, gives back the
	// value it held and reports true, as documented and as SetKey() already
	// did.
	t.Run("into a child node", func(t *testing.T) {
		node := unmarshal(t)
		child := node.Value.(*OrderedMap).Map["a"].(*Node)

		val, found, err := node.Insert(1, "a", 3)
		if err != nil {
			t.Fatal(err)
		}
		if val != 1.0 || !found {
			t.Errorf("Insert returned %v, %v; want 1, true", val, found)
		}
		// The child node found is the one that is given the new value, so that
		// anything pointing at it still points at the value in place.
		if again := node.Value.(*OrderedMap).Map["a"].(*Node); again != child {
			t.Error("Insert replaced the child node instead of using it")
		}
		if child.Value != 3 {
			t.Errorf("Child node holds %#v; want 3", child.Value)
		}
		verifyNodeContent(t, node, `a: 3 // after a
b: 2`)
	})

	// A value that was put in the OrderedMap without a node of its own is
	// wrapped in one and reported as it stands.
	t.Run("of a value that is no child node", func(t *testing.T) {
		node := unmarshal(t)
		om := node.Value.(*OrderedMap)
		om.Map["a"] = 7

		val, found, err := node.Insert(0, "a", 3)
		if err != nil {
			t.Fatal(err)
		}
		if val != 7 || !found {
			t.Errorf("Insert returned %v, %v; want 7, true", val, found)
		}
		if _, isNode := om.Map["a"].(*Node); !isNode {
			t.Errorf("Value is %T; want *hjson.Node", om.Map["a"])
		}
	})

	t.Run("that is not there yet", func(t *testing.T) {
		node := unmarshal(t)

		val, found, err := node.Insert(1, "c", 3)
		if err != nil {
			t.Fatal(err)
		}
		if val != nil || found {
			t.Errorf("Insert returned %v, %v; want nil, false", val, found)
		}
		verifyNodeContent(t, node, `a: 1 // after a
c: 3
b: 2`)
	})

	// An array has no keys to look for, so nothing is ever found in it.
	t.Run("into an array", func(t *testing.T) {
		var node Node
		if err := Unmarshal([]byte("[\n  1\n  2\n]"), &node); err != nil {
			t.Fatal(err)
		}
		val, found, err := node.Insert(0, "a", 3)
		if err != nil {
			t.Fatal(err)
		}
		if val != nil || found {
			t.Errorf("Insert returned %v, %v; want nil, false", val, found)
		}
	})

	// The two functions differ in where they put a key that was missing, not
	// in what they report for one that was there.
	t.Run("reports like SetKey", func(t *testing.T) {
		for _, key := range []string{"a", "b", "not there"} {
			insertVal, insertFound, insertErr := unmarshal(t).Insert(0, key, 3)
			setKeyVal, setKeyFound, setKeyErr := unmarshal(t).SetKey(key, 3)
			if insertErr != nil || setKeyErr != nil {
				t.Fatalf("%s: %v, %v", key, insertErr, setKeyErr)
			}
			if insertVal != setKeyVal || insertFound != setKeyFound {
				t.Errorf("%s: Insert returned %v, %v; SetKey returned %v, %v",
					key, insertVal, insertFound, setKeyVal, setKeyFound)
			}
		}
	})
}

func TestNilNodeLen(t *testing.T) {
	var n *Node
	if n.Len() != 0 {
		t.Errorf("Expected nil Node Len to be 0, got %d", n.Len())
	}
}

// Comments belong to a single value. A value that is not a Node has none, also
// when the field before it is a Node with comments.
func TestNodeCommentsStayOnTheirField(t *testing.T) {
	type nodeAndInt struct {
		A Node
		B int
	}
	type nodeAndSlice struct {
		A *Node
		B []int
	}

	for _, tc := range []struct {
		name     string
		in       interface{}
		expected string
	}{
		{
			name: "Before in a map",
			in: map[string]interface{}{
				"a": Node{Value: 1, Cm: Comments{Before: "  # one\n  "}},
				"b": 2,
			},
			expected: "{\n  # one\n  a: 1\n  b: 2\n}",
		},
		{
			name: "Key in a map",
			in: map[string]interface{}{
				"a": Node{Value: 1, Cm: Comments{Key: " /* one */ "}},
				"b": 2,
			},
			expected: "{\n  a: /* one */ 1\n  b: 2\n}",
		},
		{
			name: "After in a map",
			in: map[string]interface{}{
				"a": Node{Value: 1, Cm: Comments{After: " # one"}},
				"b": "text",
			},
			expected: "{\n  a: 1 # one\n  b: text\n}",
		},
		{
			name:     "Before in a struct",
			in:       nodeAndInt{A: Node{Value: 1, Cm: Comments{Before: "  # one\n  "}}, B: 2},
			expected: "{\n  # one\n  A: 1\n  B: 2\n}",
		},
		{
			name:     "Key in a struct",
			in:       nodeAndInt{A: Node{Value: 1, Cm: Comments{Key: " /* one */ "}}, B: 2},
			expected: "{\n  A: /* one */ 1\n  B: 2\n}",
		},
		{
			name:     "After in a struct",
			in:       nodeAndInt{A: Node{Value: 1, Cm: Comments{After: " # one"}}, B: 2},
			expected: "{\n  A: 1 # one\n  B: 2\n}",
		},
		{
			name: "InsideFirst and InsideLast",
			in: nodeAndSlice{
				A: &Node{
					Value: []interface{}{1},
					Cm:    Comments{InsideFirst: " # first", InsideLast: "    # last\n  "},
				},
				B: []int{2},
			},
			expected: "{\n  A: [ # first\n    1\n    # last\n  ]\n  B: [\n    2\n  ]\n}",
		},
		{
			name: "two nodes before a plain value",
			in: map[string]interface{}{
				"a": Node{Value: 1, Cm: Comments{Before: "  # one\n  "}},
				"b": Node{Value: 2, Cm: Comments{After: " # two"}},
				"c": 3,
				"d": 4,
			},
			expected: "{\n  # one\n  a: 1\n  b: 2 # two\n  c: 3\n  d: 4\n}",
		},
		{
			name: "nested objects",
			in: map[string]interface{}{
				"a": Node{
					Value: map[string]interface{}{
						"x": Node{Value: 1, Cm: Comments{After: " # inner"}},
						"y": 2,
					},
					Cm: Comments{After: " # outer"},
				},
				"b": map[string]interface{}{"z": 3},
			},
			expected: "{\n  a: {\n    x: 1 # inner\n    y: 2\n  } # outer\n  b: {\n    z: 3\n  }\n}",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := Marshal(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			compareStrings(t, b, tc.expected)
		})
	}

	// The same for a plain value that is added to a document that was read
	// with its comments.
	t.Run("value added to an OrderedMap", func(t *testing.T) {
		var node Node
		if err := Unmarshal([]byte("# one\na: 1 # after a"), &node); err != nil {
			t.Fatal(err)
		}
		node.Value.(*OrderedMap).Set("b", 2)
		verifyNodeContent(t, &node, "# one\na: 1 # after a\nb: 2")
	})
}

func TestNodeCommentsWithJSONMarshaler(t *testing.T) {
	var node Node
	if err := Unmarshal([]byte(`start: "old" # UTC
options: { # first
  mode: old
  # last
}`), &node); err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if _, _, err := node.SetKey("start", start); err != nil {
		t.Fatal(err)
	}
	if _, _, err := node.SetKey("options", json.RawMessage(`{"mode":"new"}`)); err != nil {
		t.Fatal(err)
	}

	// Without quotes the comment becomes part of the timestamp on the next read.
	verifyNodeContent(t, &node, `start: "2026-01-02T03:04:05Z" # UTC
options: { # first
  mode: new
  # last
}`)
}

// A comment after a single root value is stored once, also when nothing
// follows it.
func TestNodeRootValueCommentAfter(t *testing.T) {
	for _, tc := range []struct {
		in    string
		after string
	}{
		{"3 # c", " # c"},
		{"3 # c\n", " # c"},
		{"3 // c", " // c"},
		{"3 /* c */", " /* c */"},
		{"\"a\" # c", " # c"},
		{"true # c", " # c"},
		{"null # c", " # c"},
		{"# b\n3 # c", " # c"},
		{"3 # c\n# d", " # c\n# d"},
		{"3 # c\n# d\n", " # c\n# d\n"},
		{"3\n# d", "\n# d"},
		{"3", ""},
	} {
		t.Run(tc.in, func(t *testing.T) {
			var node Node
			if err := Unmarshal([]byte(tc.in), &node); err != nil {
				t.Fatal(err)
			}
			if node.Cm.After != tc.after {
				t.Errorf("Expected Cm.After %q, got %q", tc.after, node.Cm.After)
			}

			// Writing the node and reading it again must not add anything.
			b, err := Marshal(node)
			if err != nil {
				t.Fatal(err)
			}
			var node2 Node
			if err := Unmarshal(b, &node2); err != nil {
				t.Fatal(err)
			}
			if node2.Cm.After != tc.after {
				t.Errorf("Expected Cm.After %q after a round trip, got %q", tc.after, node2.Cm.After)
			}
		})
	}
}

func TestNodeCommentsWithoutRootBraces(t *testing.T) {
	for _, tc := range []struct {
		name     string
		txt      string
		expected string
	}{
		{
			name:     "# after the opening brace",
			txt:      "{ # first\na: 1\nb: 2\n}",
			expected: " # first\na: 1\nb: 2",
		},
		{
			name:     "// after the opening brace",
			txt:      "{ // first\na: 1\nb: 2\n}",
			expected: " // first\na: 1\nb: 2",
		},
		{
			name:     "block comment after the opening brace",
			txt:      "{ /* first */\na: 1\nb: 2\n}",
			expected: " /* first */\na: 1\nb: 2",
		},
		{
			name:     "# after the closing brace",
			txt:      "{\na: 1\nb: two\n} # after",
			expected: "a: 1\nb: two\n # after",
		},
		{
			name:     "block comment after the closing brace",
			txt:      "{\na: 1\nb: two\n} /* after */",
			expected: "a: 1\nb: two\n /* after */",
		},
		{
			name:     "comment on the line after the closing brace",
			txt:      "{\na: 1\nb: two\n}\n# after",
			expected: "a: 1\nb: two\n# after",
		},
		{
			name:     "comments everywhere",
			txt:      "# before\n{ # first\n# a\na: 1 # one\nb: two\n# last\n} # after\n# end",
			expected: "# before\n # first\n# a\na: 1 # one\nb: two\n# last\n # after\n# end",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var node Node
			if err := Unmarshal([]byte(tc.txt), &node); err != nil {
				t.Fatal(err)
			}
			verifyNodeContent(t, &node, tc.expected)

			// The output must hold the same data as the input.
			var before, after interface{}
			if err := Unmarshal([]byte(tc.txt), &before); err != nil {
				t.Fatal(err)
			}
			opt := DefaultOptions()
			opt.EmitRootBraces = false
			b, err := MarshalWithOptions(node, opt)
			if err != nil {
				t.Fatal(err)
			}
			if err := Unmarshal(b, &after); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, after) {
				t.Errorf("Expected %v, got %v", before, after)
			}
		})
	}
}
