package yaml2json_test

import (
	"bytes"
	_ "embed"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/MarkRosemaker/yaml2json"
	"gopkg.in/yaml.v3"
)

var (
	//go:embed example.yaml
	exampleYAML []byte
	//go:embed example.json
	exampleJSON jsontext.Value
)

func TestToJSON(t *testing.T) {
	t.Parallel()

	n := &yaml.Node{}
	if err := yaml.Unmarshal(exampleYAML, n); err != nil {
		t.Fatal(err)
	}

	got, err := yaml2json.Convert(n)
	if err != nil {
		t.Fatal(err)
	}

	equalJSON(t, got, exampleJSON)
}

func TestToJSON_Error(t *testing.T) {
	t.Parallel()

	t.Run("invalid node kind", func(t *testing.T) {
		t.Parallel()

		if _, err := yaml2json.Convert(&yaml.Node{
			Kind: yaml.SequenceNode,
			Content: []*yaml.Node{
				{}, // invalid node kind
			},
		}); err == nil {
			t.Fatal("expected error")
		} else if !errors.Is(err, io.EOF) {
			t.Fatalf("got: %q, want: %q", err, io.EOF)
		}
	})

	t.Run("doc with invalid num of content nodes", func(t *testing.T) {
		t.Parallel()

		if _, err := yaml2json.Convert(&yaml.Node{
			Kind: yaml.DocumentNode,
			Content: []*yaml.Node{
				{Kind: yaml.MappingNode},
				{Kind: yaml.ScalarNode},
			},
		}); err == nil {
			t.Fatal("expected error")
		} else if want := "expected 1 content node, got 2"; err.Error() != want {
			t.Fatalf("got: %q, want: %q", err.Error(), want)
		}
	})

	t.Run("unbalanced mapping node", func(t *testing.T) {
		t.Parallel()

		if _, err := yaml2json.Convert(&yaml.Node{
			Kind: yaml.DocumentNode,
			Content: []*yaml.Node{{
				Kind: yaml.MappingNode,
				Content: []*yaml.Node{
					{Kind: yaml.ScalarNode},
				},
			}},
		}); err == nil {
			t.Fatal("expected error")
		} else if want := "unbalanced mapping node"; err.Error() != want {
			t.Fatalf("got: %q, want: %q", err.Error(), want)
		}
	})

	t.Run("even mapping child node fails", func(t *testing.T) {
		t.Parallel()

		if _, err := yaml2json.Convert(&yaml.Node{
			Kind: yaml.MappingNode,
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode},
				{}, // invalid node kind
			},
		}); err == nil {
			t.Fatal("expected error")
		} else if !errors.Is(err, io.EOF) {
			t.Fatalf("got: %q, want: %q", err, io.EOF)
		}
	})

	t.Run("odd mapping child node fails", func(t *testing.T) {
		t.Parallel()

		if _, err := yaml2json.Convert(&yaml.Node{
			Kind: yaml.MappingNode,
			Content: []*yaml.Node{
				{}, // invalid node kind
				{Kind: yaml.ScalarNode},
			},
		}); err == nil {
			t.Fatal("expected error")
		} else if !errors.Is(err, io.EOF) {
			t.Fatalf("got: %q, want: %q", err, io.EOF)
		}
	})
}

func equalJSON(t *testing.T, got, want jsontext.Value) {
	t.Helper()

	if err := got.Indent(); err != nil {
		t.Fatalf("formatting got: %v", err)
	}

	if err := want.Indent(); err != nil {
		t.Fatalf("formatting want: %v", err)
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("got: %q, want: %q", got, want)
	}
}

// TestToJSON_ScalarKeys: JSON's keys are strings, so a key YAML reads as a number, a boolean or null, such as an
// unquoted response code, is written as its text.
func TestToJSON_ScalarKeys(t *testing.T) {
	t.Parallel()

	n := &yaml.Node{}
	if err := yaml.Unmarshal([]byte("responses:\n  200: ok\n  true: yes\n  null: z\n  1.5: x\n"), n); err != nil {
		t.Fatal(err)
	}

	got, err := yaml2json.Convert(n)
	if err != nil {
		t.Fatal(err)
	}

	equalJSON(t, got, jsontext.Value(`{"responses":{"200":"ok","true":"yes","null":"z","1.5":"x"}}`))
}

func convert(t *testing.T, in string) (string, error) {
	t.Helper()

	n := &yaml.Node{}
	if err := yaml.Unmarshal([]byte(in), n); err != nil {
		t.Fatal(err)
	}

	got, err := yaml2json.Convert(n)

	return strings.TrimSuffix(string(got), "\n"), err
}

func TestConvert(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, in, want string }{
		{"null", "[null, Null, NULL, ~, 'null', '~', '']", `[null,null,null,null,"null","~",""]`},
		{"null without a text", "a:\nb: 1", `{"a":null,"b":1}`},
		{"document without a text", "---\n", `null`},
		{"booleans", "[true, True, TRUE, false, False, FALSE, 'true']", `[true,true,true,false,false,false,"true"]`},
		{"strings YAML 1.1 has as booleans", "[yes, no, on, off, y, n]", `["yes","no","on","off","y","n"]`},
		{"integers", "[0, 42, -7, +5, -0, 1_000, '42']", `[0,42,-7,5,0,1000,"42"]`},
		{"other bases", "[0x1F, 0o17, 0b101, -0x10]", `[31,15,5,-16]`},
		{"leading zeros are decimal", "[017, 08]", `[17,8]`},
		{
			"large integers", "[18446744073709551615, -123456789012345678901234567890]",
			`[18446744073709551615,-123456789012345678901234567890]`,
		},
		{"floats", "[3.14, .5, 5., 1e3, 1.0, -1.5E-7]", `[3.14,0.5,5,1000,1,-1.5e-7]`},
		{"infinities stay as written", "[.inf, -.INF, .nan]", `[".inf","-.INF",".nan"]`},
		{"words that Go reads as numbers", "[inf, Nan, infinity, 0x1p-2]", `["inf","Nan","infinity","0x1p-2"]`},
		{"times", "[2024-01-02, 2024-01-02T03:04:05Z]", `["2024-01-02","2024-01-02T03:04:05Z"]`},
		{"tags", "[!!str 5, !!float 5, !!int '5', !!binary aGk=, !mine x]", `["5",5,5,"aGk=","x"]`},
		{"a tag its text does not fit", "[!!int x, !!bool x]", `["x","x"]`},
		{"alias as a key", "a: &k 200\n? *k\n: ok", `{"a":200,"200":"ok"}`},
		{
			"merge", "base: &b {x: 1, y: 2}\nc: {w: 0, <<: *b, y: 3, z: 4}",
			`{"base":{"x":1,"y":2},"c":{"w":0,"x":1,"y":3,"z":4}}`,
		},
		{
			"merge several", "- &a {x: 1}\n- &b {x: 2, y: 2, <<: {v: 5}}\n- <<: [*a, *b, {z: 3}]",
			`[{"x":1},{"x":2,"y":2,"v":5},{"x":1,"y":2,"v":5,"z":3}]`,
		},
		{"quoted merge key", "a: {'<<': {x: 1}}", `{"a":{"<<":{"x":1}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := convert(t, tc.in)
			if err != nil {
				t.Fatal(err)
			}

			if got != tc.want {
				t.Fatalf("got: %s, want: %s", got, tc.want)
			}
		})
	}
}

func TestConvert_Error(t *testing.T) {
	t.Parallel()

	bomb := "a0: &a0 [x, x, x]\n"
	for i := range 7 {
		bomb += fmt.Sprintf("a%d: &a%d [%s*a%d]\n", i+1, i+1, strings.Repeat(fmt.Sprintf("*a%d, ", i), 9), i)
	}

	for _, tc := range []struct{ name, in, want string }{
		{"merge a scalar", "a:\n  <<: x", "line 2: the merge key << needs a mapping or a sequence of mappings"},
		{"merge a list with a scalar", "<<: [{a: 1}, x]", "line 1: the merge key << needs a mapping or a sequence of mappings"},
		{"anchor in itself", "a: &a [1, *a]", `line 1: anchor "a" contains itself`},
		{"mapping merged into itself", "a: &a\n  b: 1\n  <<: *a", `line 3: anchor "a" contains itself`},
		{"aliases of aliases", bomb, "aliases add more than 1000000 values"},
		{"alias of an alias in a merge", "x: &x {a: 1, <<: 5}\ny:\n  <<: *x", "line 1: the merge key << needs a mapping or a sequence of mappings"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := convert(t, tc.in); err == nil {
				t.Fatal("expected error")
			} else if err.Error() != tc.want {
				t.Fatalf("got: %q, want: %q", err, tc.want)
			}
		})
	}

	for _, tc := range []struct{ name, in string }{
		{"duplicate key", "a: 1\na: 2"},
		{"sequence as a key", "? [a]\n: 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got, err := convert(t, tc.in); err == nil {
				t.Fatalf("expected error, got: %s", got)
			}
		})
	}
}
