package download

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestGracefulCancelWindows confere que o cancelamento chega ao processo como
// CTRL_BREAK (ele sai sozinho, bem antes do WaitDelay de 5 s), e não como o
// kill forçado.
func TestGracefulCancelWindows(t *testing.T) {
	if os.Getenv("SPOTDOWN_TEST_SLEEP") == "1" {
		time.Sleep(30 * time.Second) // o processo filho: espera ser interrompido
		os.Exit(0)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGracefulCancelWindows$")
	cmd.Env = append(os.Environ(), "SPOTDOWN_TEST_SLEEP=1")
	gracefulCancel(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	start := time.Now()
	cancel()
	err := cmd.Wait()
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("demorou %v para sair: o CTRL_BREAK não chegou", d)
	}
	if err == nil {
		t.Fatal("o processo deveria ter sido interrompido")
	}
	t.Logf("saiu com %v", err)
}
