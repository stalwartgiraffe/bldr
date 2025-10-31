package mp

/*
import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"path"
	"strings"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"

	"bldr/file"
)


func GuestStop() error {
	return newGuest().stop(context.Background())
}

func GuestTransfer() error {
	return newGuest().transfer(context.Background())
}

*/

/*
func GuestAddHostKey() error {
	return newGuest().addHostKey(context.Background())
}
func GuestFetchBashrc() error {
	return newGuest().fetchBashrc(context.Background())
}

func (g *guest) fetchBashrc(ctx context.Context) error {
	mg.CtxDeps(ctx, g.start)
	var err error
	g.bashrcTxt, err = readGuestFile(g.name, fmt.Sprintf("/home/%s/.bashrc", g.user))
	return err
}

// fetchAuthKeys fetches in the kvm ~/.ssh/authorized_keys
func (g *guest) fetchAuthKeys(ctx context.Context) error {
	mg.CtxDeps(ctx, g.start)
	authKeysFP := fmt.Sprintf("/home/%s/.ssh/authorized_keys", g.user)
	var err error
	g.authKeysTxt, err = readGuestFile(
		g.name,
		authKeysFP,
	)
	return err
}

const (
	minikube = "minikube"
)

func GuestInstallMiniKube() error {
	return newGuest().installMinikube(context.Background())
}
func (g *guest) installMinikube(ctx context.Context) error {
	mg.CtxDeps(ctx, g.start)
	ok, err := commandExists(g.name, minikube)
	if ok {
		return nil
	}
	if !errors.Is(err, os.ErrExist) {
		return err
	}
	_, err = execBashf(
		g.name,
		`curl -LO https://storage.googleapis.com/minikube/releases/latest/minikube-linux-amd64
         sudo install minikube-linux-amd64 /usr/local/bin/minikube`,
	)
	return err
}

func GuestFetchKubeConfig() error {
	return newGuest().fetchKubeConfig(context.Background())
}

func (g *guest) fetchKubeConfig(ctx context.Context) error {
	mg.CtxDeps(ctx, g.installMinikube)

	kubeConfigFP := fmt.Sprintf("/home/%s/.kube/config", g.user)

	var err error
	g.kubeConfig, err = readGuestFile(g.name, kubeConfigFP)
	if err == nil && 0 < len(g.kubeConfig) {
		return nil
	}

	// no config, generate a default cluster
	_, err = execBashf(
		g.name,
		`minikube start -p %s`,
		g.clusterName)
	if err != nil {
		return err
	}

	// now read in the new config
	g.kubeConfig, err = readGuestFile(g.name, kubeConfigFP)
	log.Println(g.kubeConfig)
	return err
}

func (g *guest) startCluster(ctx context.Context) error {
	mg.CtxDeps(ctx, g.fetchKubeConfig)
	return nil
}

const (
	exec        = "exec"
	mpSeperator = "--"
	bash        = "bash"
	bashCommand = "-c"
)

func readGuestFile(name string, filepath string) (string, error) {
	if _, err := guestFileExists(name, filepath); err != nil {
		return "", err
	}

	return execBashf(
		name,
		"cat '%s'",
		filepath,
	)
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

// execBashf renders a script and executes the script as a command on guest using multipass.
func execBashf(guest string, scriptFmt string, args ...any) (string, error) {
	return newCmd().output(multipass, exec, guest, mpSeperator, bash, bashCommand, fmt.Sprintf(scriptFmt, args...))
}

type cmd struct {
	output func(cmd string, args ...string) (string, error)
}

func newCmd() *cmd {
	return &cmd{
		output: sh.Output,
	}
}


*/

/*
todo rake kvm into the system
todo install docker and kubectl onto guest
todo manage snapshots
# Create a snapshot
multipass snapshot k8s-dev --name my-snapshot

# Restore a snapshot
multipass restore k8s-dev.my-snapshot

# Delete a snapshot
multipass delete k8s-dev.my-snapshot

# Get detailed info about snapshots
multipass info k8s-dev --snapshots

# Install minikube if not already installed
curl -LO https://storage.googleapis.com/minikube/releases/latest/minikube-linux-amd64
sudo install minikube-linux-amd64 /usr/local/bin/minikube


test is kubectl is installed
ubuntu@k8s-dev:~$ kubectl config view
apiVersion: v1
clusters: null
contexts: null
current-context: ""
kind: Config
users: null
*/
