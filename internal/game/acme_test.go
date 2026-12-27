package game

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The exported source assembled by the real ACME gives the same program (where ACME is installed).
func TestACME(t *testing.T) {
	acme, err := exec.LookPath("acme")
	if err != nil {
		t.Skip("no acme")
	}
	for kind := 1; kind < DemoKinds; kind++ {
		for pos := HUDTop; pos <= HUDLeft; pos++ {
			p := Demo(kind, false, pos, 2, 2)
			p.Hero.FallMode, p.Hero.Back = kind%FallModes, pos%BackChoices
			prg, _, err := p.PRG()
			if err != nil {
				t.Fatal(err)
			}
			src, _, _ := p.Source()
			dir := t.TempDir()
			os.WriteFile(filepath.Join(dir, "g.asm"), []byte(src), 0o644)
			if out, err := exec.Command(acme, "--cpu", "6510", "-f", "cbm", "-o", filepath.Join(dir, "g.prg"), filepath.Join(dir, "g.asm")).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%.600s", err, out)
			}
			if got, _ := os.ReadFile(filepath.Join(dir, "g.prg")); !bytes.Equal(got, prg) {
				t.Errorf("kind %d hud %d: ACME makes another program", kind, pos)
			}
		}
	}
}
