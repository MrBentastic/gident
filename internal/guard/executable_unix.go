//go:build !windows

package guard

import "os"

func isExecutable(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return info.Mode()&0o111 != 0, nil
}
