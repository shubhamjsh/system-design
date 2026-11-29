package fs

import (
	"fmt"
	"strings"
)

func SplitPath(path string) ([]string, error) {
	if !strings.HasPrefix(path, "/") {
		return nil, fmt.Errorf("absolute path required")
	}

	if path == "/" {
		return nil, nil
	}
	return strings.Split(strings.TrimPrefix(path, "/"), "/"), nil
}

func (fs *FileSystem) Traverse(path []string) (*Node, error) {
	curr := fs.Root

	for _, p := range path {
		if !curr.IsDir {
			return nil, fmt.Errorf("not a directory")
		}
		child, exists := curr.Children[p]
		if !exists {
			return nil, fmt.Errorf("path not found")
		}
		curr = child
	}
	return curr, nil
}
