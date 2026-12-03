// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build unix

package scripts

import (
	"os/exec"
	"syscall"
)

// setProcessGroup starts the script in its own process group, so a timeout
// reaches every child it spawns.
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
