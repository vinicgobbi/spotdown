//go:build !windows

package download

import (
	"os/exec"
	"syscall"
	"time"
)

// gracefulCancel faz o cancelamento mandar SIGTERM ao grupo de processos
// (yt-dlp e o ffmpeg que ele chama) em vez de SIGKILL só no yt-dlp: o binário
// oficial (PyInstaller) só apaga a pasta que extrai no /tmp se puder terminar
// normalmente. Se não sair em 5 s, o Go mata de vez.
func gracefulCancel(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
	cmd.WaitDelay = 5 * time.Second
}
