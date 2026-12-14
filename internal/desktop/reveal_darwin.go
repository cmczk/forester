package desktop

import (
	"context"
	"os/exec"
	"time"
)

func showProjectInFileManager(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/open", "-R", path).Run()
}
