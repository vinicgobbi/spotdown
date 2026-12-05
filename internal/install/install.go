// Package install copia o binário em uso para uma pasta de programas do
// usuário (~/.local/bin, ou %LOCALAPPDATA%\Programs\spotdown no Windows; sem
// sudo nem admin) e garante que ela está no PATH, como o "deploy-dev install"
// do deploy-tools.
package install

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// BinName é o nome do executável instalado (com ".exe" no Windows).
const BinName = "spotdown"

// Installer guarda o que depende do sistema, para dar para testar.
type Installer struct {
	GOOS     string
	Home     string
	Self     string // caminho real do binário em uso
	PathEnv  string // $PATH
	Shell    string // $SHELL
	AppLocal string // %LOCALAPPDATA% (Windows)
	// UserPath acrescenta dir ao PATH do usuário no Windows e informa se
	// mudou algo. Nil usa o PowerShell (AddToUserPath).
	UserPath func(dir string) (bool, error)
}

// New monta o Installer do ambiente atual.
func New() (*Installer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return &Installer{
		GOOS: runtime.GOOS, Home: home, Self: cleanReal(self),
		PathEnv: os.Getenv("PATH"), Shell: os.Getenv("SHELL"),
		AppLocal: os.Getenv("LOCALAPPDATA"),
	}, nil
}

func (in *Installer) windows() bool { return in.GOOS == "windows" }

// DefaultDir é a pasta de programas do usuário, que não exige sudo (nem
// admin, no Windows).
func (in *Installer) DefaultDir() string {
	if in.windows() {
		base := in.AppLocal
		if base == "" {
			base = filepath.Join(in.Home, "AppData", "Local")
		}
		return filepath.Join(base, "Programs", BinName)
	}
	return filepath.Join(in.Home, ".local", "bin")
}

// Target é onde o binário fica instalado.
func (in *Installer) Target() string {
	if in.windows() {
		return filepath.Join(in.DefaultDir(), BinName+".exe")
	}
	return filepath.Join(in.DefaultDir(), BinName)
}

// samePath compara caminhos; no Windows, sem diferenciar maiúsculas.
func (in *Installer) samePath(a, b string) bool {
	if in.windows() {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// OnPath informa se dir está no PATH.
func (in *Installer) OnPath(dir string) bool {
	want := cleanReal(dir)
	sep := ":"
	if in.windows() {
		sep = ";"
	}
	for _, d := range strings.Split(in.PathEnv, sep) {
		if d == "" {
			continue
		}
		// Só o "~" do começo é a home: no meio, é parte de um nome curto
		// do Windows (C:\Users\RUNNER~1\...).
		if d == "~" || strings.HasPrefix(d, "~/") || (in.windows() && strings.HasPrefix(d, `~\`)) {
			d = in.Home + d[1:]
		}
		if in.samePath(cleanReal(d), want) {
			return true
		}
	}
	return false
}

// Installed informa se o binário em uso é o instalado em DefaultDir e se a
// pasta está no PATH — aí não há o que oferecer.
func (in *Installer) Installed() bool {
	return in.samePath(cleanReal(in.Self), cleanReal(in.Target())) && in.OnPath(in.DefaultDir())
}

// Copy instala Self em Target: grava ao lado e renomeia por cima (troca
// atômica, mesmo com uma versão antiga em execução).
func (in *Installer) Copy() (dst string, already bool, err error) {
	dst = in.Target()
	if in.samePath(cleanReal(in.Self), cleanReal(dst)) {
		return dst, true, nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", false, err
	}
	tmp := dst + ".new"
	if err := copyFile(in.Self, tmp); err != nil {
		_ = os.Remove(tmp)
		return "", false, err
	}
	if err := Replace(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return "", false, err
	}
	return dst, false, nil
}

// Replace põe src no lugar de dst de uma vez. No Windows um .exe em execução
// não pode ser sobrescrito nem apagado, mas pode ser renomeado: o atual vira
// dst+".old", que CleanupOld apaga numa próxima execução.
func Replace(src, dst string) error {
	err := os.Rename(src, dst)
	if err == nil || runtime.GOOS != "windows" {
		return err
	}
	old := dst + ".old"
	_ = os.Remove(old)
	if os.Rename(dst, old) != nil {
		return err
	}
	if err := os.Rename(src, dst); err != nil {
		_ = os.Rename(old, dst)
		return err
	}
	return nil
}

// CleanupOld apaga as sobras de Replace (no Windows) ao lado de cada
// caminho. Falhas são ignoradas: o .old pode ainda estar em uso.
func CleanupOld(paths ...string) {
	if runtime.GOOS != "windows" {
		return
	}
	for _, p := range paths {
		_ = os.Remove(p + ".old")
	}
}

func cleanReal(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return filepath.Clean(p)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chmod(dst, 0o755)
}

// PathHint descreve onde dir entra no PATH e como: o arquivo do shell e a
// linha acrescentada, ou, no Windows, o PATH do usuário e a própria pasta.
func (in *Installer) PathHint(dir string) (where, line string) {
	if in.windows() {
		return "PATH do usuário", dir
	}
	file, line := in.ShellRC(dir)
	return file, line
}

// AddToPath põe dir no PATH de vez: no arquivo do shell ou, no Windows, na
// variável Path do usuário. Informa se mudou algo.
func (in *Installer) AddToPath(dir string) (bool, error) {
	if in.windows() {
		if in.UserPath != nil {
			return in.UserPath(dir)
		}
		return AddToUserPath(dir)
	}
	return AddToShellRC(in.ShellRC(dir))
}

// userPathScript acrescenta $env:SPOTDOWN_DIR ao Path do usuário. Lê e grava
// o valor cru no registro, para não expandir as referências %VAR% que já
// estejam lá, e depois grava e apaga uma variável qualquer pela API do .NET,
// que avisa o Explorer (WM_SETTINGCHANGE): terminais abertos a partir de
// agora já veem o PATH novo.
const userPathScript = `$ErrorActionPreference = 'Stop'
$dir = $env:SPOTDOWN_DIR
$key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
$raw = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
$parts = @($raw -split ';' | Where-Object { $_ -ne '' })
foreach ($p in $parts) {
  if ([Environment]::ExpandEnvironmentVariables($p).TrimEnd('\') -ieq $dir.TrimEnd('\')) { 'present'; exit 0 }
}
$key.SetValue('Path', (($parts + $dir) -join ';'), 'ExpandString')
$key.Close()
[Environment]::SetEnvironmentVariable('SPOTDOWN_PATH_REFRESH', '1', 'User')
[Environment]::SetEnvironmentVariable('SPOTDOWN_PATH_REFRESH', $null, 'User')
'added'`

// AddToUserPath acrescenta dir à variável Path do usuário no Windows, sem
// admin, e informa se mudou algo. Vale para os terminais abertos depois.
func AddToUserPath(dir string) (bool, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", userPathScript)
	cmd.Env = append(os.Environ(), "SPOTDOWN_DIR="+dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("acrescentando %s ao PATH do usuário: %w: %s", dir, err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)) == "added", nil
}

// ShellRC devolve o arquivo de inicialização do shell do usuário e a linha
// que põe dir no PATH.
func (in *Installer) ShellRC(dir string) (file, line string) {
	shown := dir
	if rel, err := filepath.Rel(in.Home, dir); err == nil && !strings.HasPrefix(rel, "..") {
		shown = "$HOME/" + filepath.ToSlash(rel)
	}
	switch filepath.Base(in.Shell) {
	case "fish":
		return filepath.Join(in.Home, ".config", "fish", "config.fish"), "fish_add_path " + strings.Replace(shown, "$HOME", "~", 1)
	case "bash":
		rc := ".bashrc"
		if in.GOOS == "darwin" {
			rc = ".bash_profile"
		}
		return filepath.Join(in.Home, rc), `export PATH="` + shown + `:$PATH"`
	default: // zsh: padrão no macOS e comum no Linux
		return filepath.Join(in.Home, ".zshrc"), `export PATH="` + shown + `:$PATH"`
	}
}

// AddToShellRC acrescenta line a file, a não ser que já esteja lá.
func AddToShellRC(file, line string) (bool, error) {
	b, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if strings.Contains(string(b), line) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return false, err
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return false, err
	}
	defer f.Close()
	prefix := "\n"
	if len(b) == 0 || strings.HasSuffix(string(b), "\n") {
		prefix = ""
	}
	_, err = fmt.Fprintf(f, "%s\n# spotdown\n%s\n", prefix, line)
	return err == nil, err
}
