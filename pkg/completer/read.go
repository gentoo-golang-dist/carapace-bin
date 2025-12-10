package completer

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"gopkg.in/yaml.v3"
)

func ReadSpecs(dir, group string) (CompleterMap, error) {
	var err error
	if dir, err = filepath.Abs(dir); err != nil {
		return nil, err
	}

	r := regexp.MustCompile(`[^.]+\.yaml`)

	m := make(CompleterMap)
	err = filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		switch {
		case r.MatchString(path):
			var spec struct {
				Name        string
				Description string
			}
			content, err := os.ReadFile(filepath.Join(dir, path)) // TODO slow - only need to read name/description
			if err != nil {
				return err
			}

			if err := yaml.Unmarshal(content, &spec); err != nil {
				return err
			}

			if path != spec.Name+".yaml" {
				return fmt.Errorf("spec filename %#v does not match name %#v", path, spec.Name)
			}

			m[spec.Name] = append(m[spec.Name], Completer{
				Name:        spec.Name,
				Description: spec.Description,
				Group:       "user",
				Spec:        filepath.Join(dir, path),
				Execute: func() error {
					// TODO load/execute spec
					return nil
				},
			})

		case info.IsDir():
			// TODO variants
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return m, nil
}
