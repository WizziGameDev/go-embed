package go_embed

import (
	"embed"
	_ "embed"
	"fmt"
	"testing"
)

//go:embed files/*.txt
var filesMatcher embed.FS

func TestMultipleFileWithMatcher(t *testing.T) {
	files, err := filesMatcher.ReadDir("files")
	if err != nil {
		t.Error(err)
	}

	for _, file := range files {
		// load nama file yang bukan direktory
		if !file.IsDir() {
			fmt.Println(file.Name())
			// Read file nya berdasarkan nama yang di load
			readFile, _ := filesMatcher.ReadFile("files/" + file.Name())
			fmt.Println(string(readFile))
		}
	}
}
