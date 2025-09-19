package go_embed

import (
	_ "embed"
	"fmt"
	"testing"
)

/*
	Untuk penggunaan harus (_ "embed")
	Penggunaan embed harus di variable luar, tidak bisa didalam function
*/

//go:embed version.txt
var version string

func TestEmbedFile(t *testing.T) {
	fmt.Println(version)
}
