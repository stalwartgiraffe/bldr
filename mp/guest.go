package mp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"strings"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"

	"github.com/stalwartgiraffe/bldr/dckr"
	"github.com/stalwartgiraffe/bldr/file"
)

const (
	multipass = "multipass"
	transfer  = "transfer"
	info      = "info"
	start     = "start"
	stop      = "stop"
	state     = "State"
	stopped   = "Stopped"
	running   = "Running"
	ipv4      = "IPv4"
)

type guest struct {
	// config
	name        string
	user        string
	clusterName string
	guestTmp    string

	// targets
	info        map[string]string
	authKeysTxt string
	bashrcTxt   string
	kubeConfig  string
	//minikubeProfile string

	host   *host
	docker *dckr.Docker
}

func newGuest(buildDir string, appName string) *guest {
	const kvmName = "k8s-dev"
	const kvmUser = "ubuntu"
	const clusterName = "dev-cluster"
	const dockerFile = "docker/Dockerfile"
	return &guest{
		name:        kvmName,
		user:        kvmUser,
		clusterName: clusterName,
		guestTmp:    colonFP(kvmName, "/tmp/"),
		host: &host{
			publicKeyName: "id_ed25519.pub",
		},
		docker: dckr.NewDocker(dockerFile, buildDir, appName),
	}
}

func colonFP(k, v string) string {
	return fmt.Sprintf("%s:%s", k, v)
}

func (g *guest) home() string {
	return fmt.Sprintf("/home/%s", g.user)
}

//func GuestStart() error {
//return newGuest().start(context.Background())
//}

func (g *guest) start(ctx context.Context) error {
	mg.CtxDeps(ctx, g.getInfo)
	if g.info[state] == running {
		return nil
	}
	return sh.Run(multipass, start, g.name)
}

func (g *guest) getInfo(ctx context.Context) error {
	var err error
	g.info, err = GetMultipassInfo(g.name)
	return err
}

//func GuestStop() error {
//	return newGuest().stop(context.Background())
//}

func (g *guest) stop(ctx context.Context) error {
	mg.CtxDeps(ctx, g.getInfo)
	if g.info[state] == stopped {
		return nil
	}
	return sh.Run(multipass, stop, g.name)
}

//func GuestTransfer() error {
//	return newGuest().transfer(context.Background())
//}

const buildDir = "build"

var (
	appName      = "counter-service"
	appDockerTar = path.Join(buildDir, fmt.Sprintf("%s.tar", appName))
)

func (g *guest) transfer(ctx context.Context) error {
	mg.Deps(g.docker.SaveImageToTar)
	mg.CtxDeps(ctx, g.start)
	return sh.Run(
		multipass, transfer,
		appDockerTar, g.guestTmp)
}

func (g *guest) addHostKey(ctx context.Context) error {
	mg.CtxDeps(ctx,
		g.fetchAuthKeys,
		g.readHostPublicKey,
	)
	authKeysFP := fmt.Sprintf("/home/%s/.ssh/authorized_keys", g.user)
	if strings.Contains(g.authKeysTxt, g.host.keyPub) {
		log.Printf("KVM %s contains the hosts public key", authKeysFP)
		return nil
	}

	// append host public key to guest authorized_keys
	_, err := execBashf(
		g.name,
		"echo '%s' >> '%s'",
		g.host.keyPub,
		authKeysFP,
	)
	if err != nil {
		return err
	}
	log.Printf("Append host public key to %s", authKeysFP)

	// TODO first test the mode in a deps
	// ensure authorized_keys is rw in the case of a new file
	_, err = execBashf(
		g.name,
		"chmod 600 '%s'",
		authKeysFP,
	)
	if err != nil {
		return err
	}
	log.Printf("Chmod set user rw on %s", authKeysFP)
	return nil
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

// readHostPublicKey reads in the hosts public key
func (g *guest) readHostPublicKey(ctx context.Context) error {
	g.host.home = os.Getenv("HOME")
	if g.host.home == "" {
		return errHomeNotSet
	}
	g.host.keyPubFP = path.Join(g.host.home, ".ssh", g.host.publicKeyName)

	var err error
	fv := file.NewView("")
	g.host.keyPub, err = fv.ReadFile(g.host.keyPubFP)
	return err
}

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

const (
	minikube = "minikube"
)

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
