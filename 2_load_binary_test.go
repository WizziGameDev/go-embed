package go_embed

import (
	_ "embed"
	"io/ioutil"
	"testing"
)

//go:embed test.png
var service []byte

func TestLoadBinaryFile(t *testing.T) {
	err := ioutil.WriteFile("test_new.png", service, 0666)
	if err != nil {
		t.Fatal(err)
	}
}
