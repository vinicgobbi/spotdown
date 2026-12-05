package install

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Um .exe em execução não pode ser sobrescrito no Windows; Replace o renomeia.
func TestReplaceRunningExe(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "em-uso.exe")
	if err := copyFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "PING.EXE"), exe); err != nil {
		t.Skip("sem PING.EXE para copiar:", err)
	}
	cmd := exec.Command(exe, "-n", "30", "127.0.0.1")
	cmd.Stdout = io.Discard
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })

	src := filepath.Join(dir, "novo")
	_ = os.WriteFile(src, []byte("v2"), 0o755)
	if err := os.Rename(src, exe); err == nil {
		t.Skip("este Windows deixou sobrescrever um .exe em uso")
	}
	if err := Replace(src, exe); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "v2" {
		t.Fatalf("exe = %q", b)
	}
	if _, err := os.Stat(exe + ".old"); err != nil {
		t.Fatal("o binário em uso deveria ter virado .old")
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	CleanupOld(exe)
	if _, err := os.Stat(exe + ".old"); !os.IsNotExist(err) {
		t.Error(".old deveria ter sido apagado depois que o processo saiu")
	}
}
