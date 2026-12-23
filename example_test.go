package yaml2json_test

import (
	"fmt"

	"github.com/MarkRosemaker/yaml2json"
	"gopkg.in/yaml.v3"
)

func ExampleConvert() {
	const config = `
defaults: &defaults
  timeout: 30
  retries: 3
server:
  <<: *defaults # the settings above
  timeout: 5
  tls: ~
`

	var n yaml.Node
	if err := yaml.Unmarshal([]byte(config), &n); err != nil {
		panic(err)
	}

	v, err := yaml2json.Convert(&n)
	if err != nil {
		panic(err)
	}

	fmt.Print(string(v))
	// Output: {"defaults":{"timeout":30,"retries":3},"server":{"retries":3,"timeout":5,"tls":null}}
}
