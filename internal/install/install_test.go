package install

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func testInstaller(t *testing.T) *Installer {
	t.Helper()
	home := t.TempDir()
	self := filepath.Join(t.TempDir(), "spotdown-linux-amd64")
	if err := os.WriteFile(self, []byte("binario v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	return &Installer{GOOS: "linux", Home: home, Self: cleanReal(self), PathEnv: "/usr/bin:/bin", Shell: "/usr/bin/zsh"}
}

func TestCopyAndInstalled(t *testing.T) {
	in := testInstaller(t)
	if in.Installed() {
		t.Fatal("não deveria estar instalado")
	}
	dst, already, err := in.Copy()
	if err != nil || already || dst != filepath.Join(in.Home, ".local", "bin", "spotdown") {
		t.Fatalf("dst=%s already=%v err=%v", dst, already, err)
	}
	b, _ := os.ReadFile(dst)
	st, _ := os.Stat(dst)
	if string(b) != "binario v1" || (runtime.GOOS != "windows" && st.Mode().Perm() != 0o755) {
		t.Fatalf("conteúdo %q modo %v", b, st.Mode())
	}

	// Rodando o instalado, com a pasta no PATH ("~" também vale).
	in.Self, in.PathEnv = cleanReal(dst), "~/.local/bin:/usr/bin"
	if !in.Installed() {
		t.Error("deveria constar como instalado")
	}
	if _, already, _ := in.Copy(); !already {
		t.Error("copiar o próprio instalado deveria ser no-op")
	}
	// Instalado, mas fora do PATH: ainda oferece (para acertar o PATH).
	in.PathEnv = "/usr/bin"
	if in.Installed() {
		t.Error("fora do PATH não conta como instalado")
	}
}

func TestShellRC(t *testing.T) {
	in := testInstaller(t)
	for shell, want := range map[string]string{
		"/usr/bin/zsh":  `.zshrc|export PATH="$HOME/.local/bin:$PATH"`,
		"/bin/bash":     `.bashrc|export PATH="$HOME/.local/bin:$PATH"`,
		"/usr/bin/fish": `config.fish|fish_add_path ~/.local/bin`,
	} {
		in.Shell = shell
		file, line := in.ShellRC(in.DefaultDir())
		parts := strings.Split(want, "|")
		if filepath.Base(file) != parts[0] || line != parts[1] {
			t.Errorf("%s: %s %q", shell, file, line)
		}
	}
}

func TestAddToShellRCOnce(t *testing.T) {
	file := filepath.Join(t.TempDir(), ".zshrc")
	_ = os.WriteFile(file, []byte("alias x=y"), 0o644)
	line := `export PATH="$HOME/.local/bin:$PATH"`
	for i, want := range []bool{true, false} {
		added, err := AddToShellRC(file, line)
		if err != nil || added != want {
			t.Fatalf("vez %d: added=%v err=%v", i, added, err)
		}
	}
	b, _ := os.ReadFile(file)
	if strings.Count(string(b), line) != 1 || !strings.HasPrefix(string(b), "alias x=y\n") {
		t.Errorf("rc:\n%s", b)
	}
}

func TestWindowsLayout(t *testing.T) {
	appLocal := t.TempDir()
	dir := filepath.Join(appLocal, "Programs", "spotdown")
	var got []string
	in := &Installer{
		GOOS: "windows", Home: t.TempDir(), AppLocal: appLocal,
		PathEnv:  `C:\Windows;` + strings.ToUpper(dir) + `;`,
		UserPath: func(d string) (bool, error) { got = append(got, d); return true, nil },
	}
	if in.DefaultDir() != dir || in.Target() != filepath.Join(dir, "spotdown.exe") {
		t.Fatalf("dir=%s target=%s", in.DefaultDir(), in.Target())
	}
	// PATH separado por ";" e sem diferenciar maiúsculas.
	if !in.OnPath(dir) {
		t.Error("deveria achar a pasta no PATH")
	}
	in.PathEnv = `C:\Windows`
	if in.OnPath(dir) {
		t.Error("não deveria achar a pasta no PATH")
	}
	// "~" no meio é nome curto do Windows (8.3), não a home.
	short := &Installer{GOOS: "windows", Home: `C:\Users\runneradmin`, AppLocal: `C:\Users\RUNNER~1\AppData\Local`}
	short.PathEnv = `C:\Windows;` + short.DefaultDir()
	if !short.OnPath(short.DefaultDir()) {
		t.Errorf("deveria achar %s no PATH", short.DefaultDir())
	}
	if where, line := in.PathHint(dir); where != "PATH do usuário" || line != dir {
		t.Errorf("PathHint = %q, %q", where, line)
	}
	if added, err := in.AddToPath(dir); !added || err != nil || len(got) != 1 || got[0] != dir {
		t.Errorf("AddToPath = %v, %v; chamadas %q", added, err, got)
	}
}

func TestReplaceAndCleanupOld(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "novo"), filepath.Join(dir, "spotdown")
	_ = os.WriteFile(src, []byte("v2"), 0o755)
	_ = os.WriteFile(dst, []byte("v1"), 0o755)
	if err := Replace(src, dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "v2" {
		t.Fatalf("dst = %q", b)
	}
	_ = os.WriteFile(dst+".old", []byte("v1"), 0o755)
	CleanupOld(dst)
	_, err := os.Stat(dst + ".old")
	if runtime.GOOS == "windows" && !os.IsNotExist(err) {
		t.Error(".old deveria ter sido apagado")
	}
}
