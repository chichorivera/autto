// Package themes embebe los themes oficiales en el binario.
package themes

import (
	"embed"
	"io/fs"
)

//go:embed vitrina/theme.json vitrina/templates vitrina/assets
var embedded embed.FS

// Default devuelve el theme oficial "Vitrina".
func Default() fs.FS {
	sub, err := fs.Sub(embedded, "vitrina")
	if err != nil {
		panic(err)
	}
	return sub
}
