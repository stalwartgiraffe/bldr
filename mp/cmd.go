package mp

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/magefile/mage/sh"
)

type cmd struct {
	output func(cmd string, args ...string) (string, error)
}

func newCmd() *cmd {
	return &cmd{
		output: sh.Output,
	}
}

func guestFileExists(name string, filepath string) (bool, error) {
	existsTxt, err := execBashf( // distinguish does not exist and empty file
		name,
		`test -f %s && echo "true" || echo "false"`,
		filepath,
	)
	if err != nil {
		return false, err
	}
	if existsTxt == "false" {
		return false, fmt.Errorf("%w %s:%s ", fs.ErrNotExist, name, filepath)
	}
	return true, nil
}

// commandExists returns true if cmd is in the path on guest
func commandExists(name string, cmd string) (bool, error) {
	existsTxt, err := execBashf( // distinguish does not exist and empty file
		name,
		`command -v %s >/dev/null 2>&1 && echo "true" || echo "false"`,
		cmd,
	)
	if err != nil {
		return false, err
	}
	if existsTxt == "false" {
		return false, fmt.Errorf("%w %s:%s ", os.ErrExist, name, cmd)
	}
	return true, nil
}

const (
	exec        = "exec"
	mpSeperator = "--"
	bash        = "bash"
	bashCommand = "-c"
)

// execBashf renders a script and executes the script as a command on guest using multipass.
func execBashf(guest string, scriptFmt string, args ...any) (string, error) {
	return newCmd().output(multipass, exec, guest, mpSeperator, bash, bashCommand, fmt.Sprintf(scriptFmt, args...))
}
