package completer

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
)

type CompleterMap map[string][]Completer

func (c CompleterMap) Format(pkg string) string {
	return fmt.Sprintf(`package %s

import (
	"github.com/carapace-sh/carapace-bin/pkg/completer"
%s)

%s
`, pkg, c.FormatImports(), c.FormatCompleters())
}

func (c CompleterMap) FormatImports() string {
	s := make([]string, 0)
	for _, group := range c {
		for _, completer := range group {
			s = append(s, completer.FormatImport())
		}
	}
	sort.Strings(s)
	return strings.Join(s, "\n")
}

func (c CompleterMap) FormatCompleters() string {
	s := make([]string, 0)
	for _, name := range slices.Sorted(maps.Keys(c)) {
		sVariants := make([]string, 0)
		for _, variant := range c[name] {
			sVariants = append(sVariants, fmt.Sprint(variant.FormatCompleter()))
		}
		s = append(s, fmt.Sprintf("%q: {\n%s,\n}", name, strings.Join(sVariants, ",\n")))
	}
	return fmt.Sprintf(`var completers = completer.CompleterMap{
%s,			
}`, strings.Join(s, ",\n"))
}
