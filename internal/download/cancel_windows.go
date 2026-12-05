package download

import (
	"io"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

var generateConsoleCtrlEvent = syscall.NewLazyDLL("kernel32.dll").NewProc("GenerateConsoleCtrlEvent")

// gracefulCancel põe o yt-dlp num grupo de processos próprio e, ao cancelar,
// manda CTRL_BREAK só para esse grupo (yt-dlp e o ffmpeg que ele chama): o
// binário oficial (PyInstaller) só apaga a pasta _MEI que extrai no %TEMP% se
// puder terminar normalmente. Sem console para receber o evento, derruba a
// árvore com taskkill. Se não sair em 5 s, o Go mata de vez.
func gracefulCancel(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	cmd.Cancel = func() error {
		pid := cmd.Process.Pid
		if r, _, _ := generateConsoleCtrlEvent.Call(syscall.CTRL_BREAK_EVENT, uintptr(pid)); r != 0 {
			return nil
		}
		kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid))
		kill.Stdout, kill.Stderr = io.Discard, io.Discard
		if err := kill.Run(); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	cmd.WaitDelay = 5 * time.Second
}
