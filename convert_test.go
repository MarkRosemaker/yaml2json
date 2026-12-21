package yaml2json_test

import (
	"bytes"
	_ "embed"
	"encoding/json/jsontext"
	"errors"
	"io"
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
