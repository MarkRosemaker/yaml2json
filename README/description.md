`yaml2json` is a Go package that converts YAML to JSON text, for use with [JSON v2](https://pkg.go.dev/encoding/json/v2).

It is for Go programs that have code for JSON and are given YAML: convert the YAML first, and everything after that is
the JSON code you have. The keys keep their order, which is lost when YAML is read into a Go map.

To read YAML into Go types in one call, use [`yaml`](https://github.com/MarkRosemaker/yaml), which is built on this
package. [`json2yaml`](https://github.com/MarkRosemaker/json2yaml) converts the other way.
