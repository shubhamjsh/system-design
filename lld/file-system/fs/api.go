package fs

import (
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"
)

func (fs *FileSystem) Mkdir(p string) error {
	parts, err := SplitPath(p)
	if err != nil {
		return err
	}

	fs.Mu.Lock()
	defer fs.Mu.Unlock()

	curr := fs.Root
	for _, name := range parts {
		child, exists := curr.Children[name]
		if !exists {
			child = NewNode(name, true)
			curr.Children[name] = child
			curr.ModifiedAt = time.Now()
		}
		if !child.IsDir {
			return fmt.Errorf("directory already exists")
		}
		curr = child
	}
	return nil
}

func (fs *FileSystem) Touch(p string) error {
	parts, err := SplitPath(p)
	if err != nil {
		return err
	}

	if len(parts) == 0 {
		return fmt.Errorf("invalid file path")
	}

	fs.Mu.Lock()
	defer fs.Mu.Unlock()

	fileName := parts[len(parts)-1]
	parent, err := fs.Traverse(parts[:len(parts)-1])
	if err != nil {
		return err
	}
	if node, exists := parent.Children[fileName]; exists {
		if node.IsDir {
			return fmt.Errorf("directory already exists")
		}
		node.ModifiedAt = time.Now()
		return nil
	}

	parent.Children[fileName] = NewNode(fileName, false)
	parent.ModifiedAt = time.Now()
	return nil
}

func (fs *FileSystem) Write(p string, content []byte, appendMode bool) error {
	parts, err := SplitPath(p)
	if err != nil {
		return err
	}

	fs.Mu.Lock()
	defer fs.Mu.Unlock()

	node, err := fs.Traverse(parts)
	if err != nil {
		return err
	}
	if node.IsDir {
		return fmt.Errorf("cannot write to a directory")
	}

	if appendMode {
		node.Content = append(node.Content, content...)
	} else {
		node.Content = append([]byte(nil), content...)
	}
	node.ModifiedAt = time.Now()
	return nil
}

func (fs *FileSystem) Read(p string) ([]byte, error) {
	parts, err := SplitPath(p)
	if err != nil {
		return nil, err
	}

	fs.Mu.RLock()
	defer fs.Mu.RUnlock()

	node, err := fs.Traverse(parts)
	if err != nil {
		return nil, err
	}
	if node.IsDir {
		return nil, fmt.Errorf("cannot read from directory")
	}
	// Why return a copy? Returning the underlying byte slice would allow callers
	// to modify internal file content without acquiring a lock.
	return append([]byte(nil), node.Content...), nil
}

func (fs *FileSystem) Ls(p string) ([]string, error) {
	parts, err := SplitPath(p)
	if err != nil {
		return nil, err
	}

	fs.Mu.RLock()
	defer fs.Mu.RUnlock()

	node, err := fs.Traverse(parts)
	if err != nil {
		return nil, err
	}

	if !node.IsDir {
		return []string{node.Name}, nil
	}
	result := []string{}
	for name := range node.Children {
		result = append(result, name)
	}
	sort.Strings(result)
	return result, nil
}

func (fs *FileSystem) Remove(
	p string, recursive bool,
) error {
	parts, err := SplitPath(p)
	if err != nil {
		return err
	}

	if len(parts) == 0 {
		return errors.New("cannot delete root")
	}

	fs.Mu.Lock()
	defer fs.Mu.Unlock()

	parent, err := fs.Traverse(parts[:len(parts)-1])
	if err != nil {
		return err
	}

	name := parts[len(parts)-1]

	node, exists := parent.Children[name]
	if !exists {
		return errors.New("path not found")
	}

	if node.IsDir && len(node.Children) > 0 && !recursive {
		return errors.New("directory is not empty")
	}

	delete(parent.Children, name)
	parent.ModifiedAt = time.Now()

	return nil
}

func (fs *FileSystem) Move(src, dst string) error {
	s, err := SplitPath(src)
	if err != nil {
		return err
	}

	d, err := SplitPath(dst)
	if err != nil {
		return err
	}

	if len(s) == 0 || len(d) == 0 {
		return errors.New("cannot move root")
	}

	fs.Mu.Lock()
	defer fs.Mu.Unlock()

	node, err := fs.Traverse(s)
	if err != nil {
		return err
	}

	srcPath := path.Clean(src)
	dstPath := path.Clean(dst)

	if srcPath == dstPath {
		return nil
	}

	if node.IsDir &&
		strings.HasPrefix(dstPath, srcPath+"/") {
		return errors.New("cannot move into own subtree")
	}

	srcParent, err := fs.Traverse(s[:len(s)-1])
	if err != nil {
		return err
	}

	dstParent, err := fs.Traverse(d[:len(d)-1])
	if err != nil {
		return err
	}

	if !dstParent.IsDir {
		return errors.New("invalid destination")
	}

	dstName := d[len(d)-1]

	if _, exists := dstParent.Children[dstName]; exists {
		return errors.New("destination already exists")
	}

	delete(srcParent.Children, s[len(s)-1])

	node.Name = dstName
	dstParent.Children[dstName] = node

	now := time.Now()
	srcParent.ModifiedAt = now
	dstParent.ModifiedAt = now

	return nil
}
