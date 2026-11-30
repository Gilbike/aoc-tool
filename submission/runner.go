package submission

import (
	"bytes"
	"os/exec"
	"strings"
)

func getSolutionFromRunner(command string) (string, bool) {
	var stdout, stderr bytes.Buffer

	parts := strings.Split(strings.TrimSpace(command), " ")
	cmd := exec.Command(parts[0], parts[1:]...)

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return stderr.String(), false
	}

	return stdout.String(), true
}
