package desktop

import (
	"context"
	"errors"
	"os/exec"
	"syscall"
	"time"
)

func showProjectInFileManager(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	err := cmd.Run()
	// Explorer can exit with a nonzero status after opening the selection.
	var exitErr *exec.ExitError
	if ctx.Err() == nil && errors.As(err, &exitErr) {
		return nil
	}
	return err
}
