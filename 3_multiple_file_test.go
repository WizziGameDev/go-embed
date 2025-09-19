package go_embed

import (
	"embed"
	_ "embed"
	"fmt"
	"testing"
)

/*
	Kalau biasa lebih baik 1 file 1 variable
	Kalau pakai embed.FS harus read file dlu
*/

//go:embed files/a.txt
//go:embed files/b.txt
//go:embed files/c.txt
var files embed.FS

func TestMultipleFileWithFS(t *testing.T) {
	a, _ := files.ReadFile("files/a.txt") // full name embed
	fmt.Println(string(a))

	b, _ := files.ReadFile("files/b.txt")
	fmt.Println(string(b))

	c, _ := files.ReadFile("files/c.txt")
	fmt.Println(string(c))
}
