// Command testraum writes the test room: testraum.prg and testraum.asm into the folder given.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"c64jumprun/internal/jump"
)

func main() {
	dir := "dist"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	prg, _, src, err := jump.PRG(jump.Default())
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, "testraum.asm"), []byte(src), 0o644)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, "testraum.prg"), prg, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(len(prg), "bytes")
}
