package main

import (
	"fmt"
	fs "system-design/lld/file-system/fs"
)

func main() {
	fs := fs.NewFileSystem()

	errM := fs.Mkdir("/home/user")
	fmt.Printf("mkdir error: %s\n", errM)

	errT := fs.Touch("/home/user/notes.txt")
	fmt.Printf("touch error: %s\n", errT)

	errW := fs.Write("/home/user/notes.txt", []byte("Hello"), false)
	fmt.Printf("write error: %s\n", errW)

	data, _ := fs.Read("/home/user/notes.txt")
	fmt.Printf("read data: %s\n", data)

	// Hello World

	files, _ := fs.Ls("/home/user")
	fmt.Printf("ls files: %s\n", files)

	// [notes.txt]

	errMove := fs.Move("/home/user/notes.txt", "/home/notes.txt")
	fmt.Printf("move error: %s\n", errMove)

	errR := fs.Remove("/home/user", false)
	fmt.Printf("remove error: %s\n", errR)

}
