package internal

import "os/exec"

// INTENTIONAL VULNERABILITY: command injection risk
// Do NOT use this pattern in production.
func Execute(cmd string) (string, error) {
	out, err := exec.Command("sh", "-c", cmd).Output()
	return string(out), err
}
