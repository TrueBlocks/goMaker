package types

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// readClassToml reads a class definition file. Unlike a plain toml read, a setting goMaker does
// not know (usually a typo) is an error, so it can't be silently ignored.
func readClassToml(path string, destination interface{}) error {
	contents, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	decoder := toml.NewDecoder(bytes.NewReader(contents))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(destination); err != nil {
		var unknown *toml.StrictMissingError
		if errors.As(err, &unknown) {
			return fmt.Errorf("unknown setting in %s (a typo?):\n%s", path, unknown.String())
		}
		return fmt.Errorf("failed to parse %s: %w", path, err)
	}
	return nil
}
