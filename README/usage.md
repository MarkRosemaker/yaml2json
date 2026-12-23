```sh
go get github.com/MarkRosemaker/yaml2json
```

`Convert` takes a node that [`gopkg.in/yaml.v3`](https://pkg.go.dev/gopkg.in/yaml.v3) has parsed:

```go
package main

import (
	"fmt"

	"github.com/MarkRosemaker/yaml2json"
	"gopkg.in/yaml.v3"
)

const config = `
defaults: &defaults
  timeout: 30
  retries: 3
server:
  <<: *defaults # the settings above
  timeout: 5
  tls: ~
`

func main() {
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
```

## How YAML Becomes JSON

- **Values** have the type `gopkg.in/yaml.v3` gives them: `~` and nothing at all are null, `0x1F` is 31, `"42"` in quotes is a string. Integers keep all of their digits.
- **What JSON has no type for** becomes a string of its text: times, `.inf` and `.nan`, and the values of tags of your own.
- **Keys** are always strings, so a response code `200:` becomes `"200"`.
- **Aliases** are replaced by what they stand for, and the merge key `<<` by the entries it adds.
- **Comments** are dropped.
- **Aliases of aliases** that would grow a small input beyond a million values are an error, so YAML from others cannot fill the memory.
