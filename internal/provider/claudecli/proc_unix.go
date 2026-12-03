// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build unix

package claudecli

import (
	"os/exec"
	"syscall"
)

// setProcessGroup starts the CLI in its own process group, so cancelling
// reaches every child it spawns (tools, MCP servers).
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func terminate(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
}

func kill(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
