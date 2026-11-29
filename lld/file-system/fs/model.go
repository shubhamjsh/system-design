package fs

import (
	"sync"
	"time"
)

type Node struct {
	Name       string
	IsDir      bool
	Children   map[string]*Node
	Content    []byte
	CreatedAt  time.Time
	ModifiedAt time.Time
}

type FileSystem struct {
	Root *Node
	Mu   sync.RWMutex
}

func NewNode(name string, isDir bool) *Node {
	node := &Node{
		Name:       name,
		IsDir:      isDir,
		CreatedAt:  time.Now(),
		ModifiedAt: time.Now(),
	}

	if isDir {
		node.Children = make(map[string]*Node)
	}
	return node
}

func NewFileSystem() *FileSystem {
	return &FileSystem{
		Root: NewNode("/", true),
	}
}
