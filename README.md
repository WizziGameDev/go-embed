# Go Embed Examples

Proyek ini mendemonstrasikan berbagai cara menggunakan fitur `go:embed` di Go untuk menyematkan file ke dalam binary aplikasi.

## Deskripsi

`go:embed` adalah direktif yang diperkenalkan di Go 1.16 yang memungkinkan pengembang untuk menyematkan file statis langsung ke dalam binary aplikasi. Fitur ini sangat berguna untuk:

- Menyematkan file konfigurasi
- Menyimpan asset statis (gambar, CSS, JavaScript)
- Menyertakan template atau file teks
- Mengurangi dependensi eksternal

## Struktur File

```
go_embed/
├── version.txt
├── test.png
└── files/
    ├── a.txt
    ├── b.txt
    └── c.txt
```

## Contoh Implementasi

### 1. Embed File Teks (`TestEmbedFile`)

Mendemonstrasikan cara menyematkan file teks sederhana ke dalam variabel string.

```go
package go_embed

import (
    _ "embed"
    "fmt"
    "testing"
)

//go:embed version.txt
var version string

func TestEmbedFile(t *testing.T) {
    fmt.Println(version) // Output: isi dari version.txt
}
```

**Fitur:**
- Menyematkan file teks sebagai string
- Akses langsung tanpa perlu membaca file

### 2. Embed File Binary (`TestLoadBinaryFile`)

Menunjukkan cara menyematkan file binary (gambar) dan menyimpannya kembali.

```go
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
```

**Fitur:**
- Menyematkan file binary sebagai byte slice
- Kemampuan untuk menulis ulang file yang disematkan

### 3. Embed Multiple Files dengan `embed.FS` (`TestMultipleFileWithFS`)

Menggunakan `embed.FS` untuk menyematkan multiple file secara eksplisit.

```go
package go_embed

import (
	"embed"
	_ "embed"
	"fmt"
	"testing"
)

//go:embed files/a.txt
//go:embed files/b.txt
//go:embed files/c.txt
var files embed.FS

func TestMultipleFileWithFS(t *testing.T) {
	a, _ := files.ReadFile("files/a.txt")
	fmt.Println(string(a))
	
	b, _ := files.ReadFile("files/b.txt")
	fmt.Println(string(b))
}
```

**Fitur:**
- Menyematkan beberapa file secara eksplisit
- Menggunakan file system interface
- Perlu membaca file secara individual

### 4. Embed dengan Pattern Matching (`TestMultipleFileWithMatcher`)

Menggunakan wildcard pattern untuk menyematkan semua file dengan ekstensi tertentu.

```go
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
	files, _ := filesMatcher.ReadDir("files")
	
	for _, file := range files {
		if !file.IsDir() {
			fmt.Println(file.Name())
			content, _ := filesMatcher.ReadFile("files/" + file.Name())
			fmt.Println(string(content))
		}
	}
}
```

**Fitur:**
- Pattern matching dengan wildcard `*`
- Dapat membaca direktori dan iterasi semua file
- Lebih fleksibel untuk file yang banyak

## Aturan Penting

1. **Import Required**: Harus mengimpor `_ "embed"` untuk menggunakan direktif embed
2. **Variable Scope**: Variable embed harus dideklarasikan di level package, tidak bisa di dalam function
3. **File System**: Untuk multiple file, lebih baik menggunakan `embed.FS` dibanding variable individual
4. **Pattern Support**: Mendukung wildcard pattern untuk matching multiple file

## Cara Menjalankan

```bash
# Jalankan semua test
go test

# Jalankan test spesifik
go test -run TestEmbedFile
go test -run TestLoadBinaryFile
go test -run TestMultipleFileWithFS
go test -run TestMultipleFileWithMatcher
```

## Keuntungan

- **Self-contained**: Binary aplikasi menyertakan semua file yang dibutuhkan
- **Performance**: File sudah dimuat di memory, tidak perlu disk I/O saat runtime
- **Deployment**: Mudah dalam deployment karena tidak ada file eksternal
- **Security**: File tidak bisa dimodifikasi setelah compile

## Catatan

- File yang di-embed akan meningkatkan ukuran binary
- Cocok untuk file kecil hingga menengah
- Untuk file besar, pertimbangkan alternatif lain seperti external storage