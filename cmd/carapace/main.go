package main

import (
	"fmt"
	"strings"

	"github.com/carapace-sh/carapace-bin/cmd/carapace/cmd"
)

var commit, date string
var version = "develop"

//go:generate sh -c "go run ../carapace-generate completers --code ../../completers darwin > cmd/completers_darwin.go"
//go:generate sh -c "go run ../carapace-generate completers --code ../../completers linux > cmd/completers_linux.go"
//go:generate sh -c "go run ../carapace-generate completers --code ../../completers windows > cmd/completers_windows.go"
//go:generate sh -c "go run ../carapace-generate completers --code ../../completers_release darwin > cmd/completers_release_darwin.go"
//go:generate sh -c "go run ../carapace-generate completers --code ../../completers_release linux > cmd/completers_release_linux.go"
//go:generate sh -c "go run ../carapace-generate completers --code ../../completers_release windows > cmd/completers_release_windows.go"
func main() {
	if strings.Contains(version, "SNAPSHOT") {
		version += fmt.Sprintf(" (%v) [%v]", date, commit)
	}
	cmd.Execute(version)
}
