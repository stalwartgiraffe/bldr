package mp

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
)

/*
var (

	buildTime = time.Now().Format(time.RFC3339)
	gitCommit string

)

	func init() {
		if b, err := sh.Output("git", "rev-parse", "--short", "HEAD"); err == nil {
			gitCommit = b
		}
	}

// CI Full CI pipeline

	func CI() {
		mg.SerialDeps(Build.All, Docker.Build)
	}

type Build mg.Namespace

	func (Build) Clean() error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		return NewFileView(cwd).RemoveIfExists( // CLAUDE fix this compile error
			appOutput,
			dbgOutput,
			appDockerTar,
		)
	}

const (

)

var (

	// use path over string concat because of windows
	appOutput    = path.Join(buildDir, appName)
	dbgOutput    = path.Join(buildDir, appName) + "-debug"
	appDockerTar = path.Join(buildDir, fmt.Sprintf("%s.tar", appName))

)

// Prod Build production binary

	func (Build) Prod() error {
		return buildStatic(runtime.GOOS, runtime.GOARCH, appOutput)
	}

const (

	// see https://pkg.go.dev/cmd/go
	g0                  = "go"
	build               = "build"
	test                = "test"
	forcePackageRebuild = "-a"
	allRecursive        = "./..."
	cgo                 = "cgo"
	smallNoDbg          = "-w -s"
	installSuffix       = "-installsuffix"
	linkFlags           = "-ldflags"
	outFile             = "-o"

	cgoEnv    = "CGO_ENABLED"
	zero      = "0"
	goosEnv   = "GOOS"
	goArchEnv = "GOARCH"

)

var ()

	func buildStatic(goos, goarch, output string) error {
		envs := osArch(goos, goarch)
		envs[cgoEnv] = zero // static binary for alpine
		return sh.RunWith(
			envs,
			g0, build,
			forcePackageRebuild,
			installSuffix, cgo,
			linkFlags, smallNoDbg,
			outFile, output,
		)
	}

// Debug builds a binary that is debugable.

	func (Build) Debug(ctx context.Context) error {
		mg.CtxDeps(ctx, Build.Test)
		return buildDebug(runtime.GOOS, runtime.GOARCH, dbgOutput)
	}

	func buildDebug(goos, goarch, output string) error {
		return sh.RunWith(
			osArch(goos, goarch),
			g0, build, outFile, output,
		)
	}

	func osArch(goos, goarch string) map[string]string {
		return map[string]string{
			goosEnv:   goos,
			goArchEnv: goarch,
		}
	}

	func (Build) Test(ctx context.Context) error {
		return buildTests(runtime.GOOS, runtime.GOARCH, appOutput)
	}

	func buildTests(goos, goarch, output string) error {
		envs := osArch(goos, goarch)
		envs[cgoEnv] = zero // static binary for alpine
		return sh.RunWith(
			envs,
			g0, test,
			allRecursive,
		)
	}

// All Build for all platforms

	func (b Build) All(ctx context.Context) error {
		mg.Deps(func() error {
			return os.MkdirAll(buildDir, 0755)
		})

		if err := b.Prod(); err != nil {
			return err
		}
		if err := b.Debug(ctx); err != nil {
			return err
		}
		return nil
	}

type Docker mg.Namespace

const (

	docker     = "docker"
	save       = "save"
	file       = "--file"
	dockerFile = "docker/Dockerfile"
	tag        = "--tag"
	currentDir = "."
	noCache    = "--no-cache"
	pull       = "--pull"
	output     = "--output"

)

	func (Docker) Build(ctx context.Context) error {
		mg.CtxDeps(ctx, Build.Prod)
		return sh.Run(docker, build,
			file, dockerFile,
			tag, dockerTag,
			currentDir)

}

// NoCache pulls the docker images and discard caches.
// This is like a clean rebuild all for docker.
// Useful when debugging Dockerfile

	func (Docker) NoCache(ctx context.Context) error {
		mg.CtxDeps(ctx, Build.Prod)
		return sh.Run(docker, build,
			file, dockerFile,
			noCache,
			pull,
			tag, dockerTag,
			currentDir)
	}

	func (Docker) Save(ctx context.Context) error {
		mg.CtxDeps(ctx, Docker.Build)
		return sh.Run(
			docker, save, dockerTag,
			output, appDockerTar,
		)
	}
*/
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

var ()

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

	host host
}

type host struct {
	home          string
	publicKeyName string
	keyPubFP      string
	keyPub        string
}

var (

//	dockerTag = colonFP(appName, "latest")

)

func colonFP(k, v string) string {
	return fmt.Sprintf("%s:%s", k, v)
}

func newGuest() *guest {
	const kvmName = "k8s-dev"
	const kvmUser = "ubuntu"
	const clusterName = "dev-cluster"
	return &guest{
		name:        kvmName,
		user:        kvmUser,
		clusterName: clusterName,
		guestTmp:    colonFP(kvmName, "/tmp/"),
		host: host{
			publicKeyName: "id_ed25519.pub",
		},
	}
}

func (g *guest) home() string {
	return fmt.Sprintf("/home/%s", g.user)
}

func (g *guest) getInfo(ctx context.Context) error {
	var err error
	g.info, err = GetMultipassInfo(g.name)
	return err
}

func (g *guest) start(ctx context.Context) error {
	mg.CtxDeps(ctx, g.getInfo)
	if g.info[state] == running {
		return nil
	}
	return sh.Run(multipass, start, g.name)
}

func GuestStart() error {
	return newGuest().start(context.Background())
}

func (g *guest) stop(ctx context.Context) error {
	mg.CtxDeps(ctx, g.getInfo)
	if g.info[state] == stopped {
		return nil
	}
	return sh.Run(multipass, stop, g.name)
}

func GuestStop() error {
	return newGuest().stop(context.Background())
}

func GuestTransfer() error {
	return newGuest().transfer(context.Background())
}

const buildDir = "build"

var (
	appName      = "counter-service"
	appDockerTar = path.Join(buildDir, fmt.Sprintf("%s.tar", appName))
)

func (g *guest) transfer(ctx context.Context) error {
	mg.CtxDeps(ctx, Docker.Save, g.start)
	return sh.Run(
		multipass, transfer,
		appDockerTar, g.guestTmp)
}

func GuestAddHostKey() error {
	return newGuest().addHostKey(context.Background())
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

func GuestFetchBashrc() error {
	return newGuest().fetchBashrc(context.Background())
}

func (g *guest) fetchBashrc(ctx context.Context) error {
	mg.CtxDeps(ctx, g.start)
	var err error
	g.bashrcTxt, err = readGuestFile(g.name, fmt.Sprintf("/home/%s/.bashrc", g.user))
	return err
}

var errHomeNotSet = errors.New("The home environment variable is not set on host.")

// readHostPublicKey reads in the hosts public key
func (g *guest) readHostPublicKey(ctx context.Context) error {
	g.host.home = os.Getenv("HOME")
	if g.host.home == "" {
		return errHomeNotSet
	}
	g.host.keyPubFP = path.Join(g.host.home, ".ssh", g.host.publicKeyName)

	var err error
	fv := view.NewView("")
	g.host.keyPub, err = fv.ReadFile(g.host.keyPubFP)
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

type multipassInfo struct {
	cmd
}

func newMultipassInfo() *multipassInfo {
	return &multipassInfo{
		cmd: *newCmd(),
	}
}

func GetMultipassInfo(name string) (map[string]string, error) {
	return newMultipassInfo().get(name)
}

// TODO discard bespoke parsing
// we can emit the info a structured txt format (yaml, et al)
// multipass info k8s-dev --format yaml
func (g *multipassInfo) get(name string) (map[string]string, error) {
	out, err := g.output(multipass, info, name)
	if err != nil {
		return nil, err
	}
	info := make(map[string]string)
	prevKey := ""
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		if len(line) < 1 {
			continue
		}
		if prevKey == ipv4 {
			if containsIPWithOptionalPort(line) {
				info[prevKey] = info[prevKey] + " " + line
				continue
			}
		}
		kv := strings.Split(line, ":")
		if len(kv) != 2 {
			return nil, fmt.Errorf("multipass info returned unexpected output:\n%s", out)
		}
		key, value := strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1])
		info[key] = value
		prevKey = key
	}
	return info, nil
}

func containsIPWithOptionalPort(s string) bool {
	// Try parsing as host:port first
	host, _, err := net.SplitHostPort(s)
	if err == nil {
		return net.ParseIP(host) != nil
	}

	return net.ParseIP(s) != nil
}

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
