// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
//go:build !unix

package scripts

import "os/exec"

func setProcessGroup(*exec.Cmd) {}
