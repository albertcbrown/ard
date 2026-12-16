//go:build linux

package jobexec

import (
	"os/exec"
	"testing"
	"time"
)

// Not parallel: waitid(P_ALL) sees every child of the test process.
func TestPeekChild(t *testing.T) {
	t.Run("no exited child", func(t *testing.T) {
		sleeper := exec.Command("sleep", "60")
		if err := sleeper.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = sleeper.Process.Kill()
			_ = sleeper.Wait()
		})
		if pid := peekChild(); pid != 0 {
			t.Fatalf("peekChild() = %d, want 0", pid)
		}
	})

	cmd := exec.Command("true")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	want := cmd.Process.Pid
	got := 0
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if got = peekChild(); got == want {
			break
		}
	}
	if got != want {
		_ = cmd.Wait()
		t.Fatalf("peekChild() = %d, want %d", got, want)
	}

	t.Run("not reaped", func(t *testing.T) {
		if pid := peekChild(); pid != want {
			t.Fatalf("second peekChild() = %d, want %d", pid, want)
		}
		if err := cmd.Wait(); err != nil {
			t.Fatalf("Wait after peek: %v", err)
		}
		if pid := peekChild(); pid != 0 {
			t.Fatalf("peekChild() after Wait = %d, want 0", pid)
		}
	})
}
