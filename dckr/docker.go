package dckr

import (
	"context"
	"fmt"
	"path"

	"github.com/magefile/mage/sh"
)

const (
	docker     = "docker"
	build      = "build"
	save       = "save"
	file       = "--file"
	dockerFile = "docker/Dockerfile"
	tag        = "--tag"
	currentDir = "."
	noCache    = "--no-cache"
	pull       = "--pull"
	output     = "--output"
)

func ColonFP(k, v string) string {
	return fmt.Sprintf("%s:%s", k, v)
}

type Docker struct {
	DockerFile   string
	DockerTag    string
	AppDockerTar string
}

func NewDocker(buildDir string, appName string) *Docker {
	return &Docker{
		DockerFile:   "docker/Dockerfile",
		DockerTag:    colonFP(appName, "latest"),
		AppDockerTar: path.Join(buildDir, fmt.Sprintf("%s.tar", appName)),
	}
}

func colonFP(k, v string) string {
	return fmt.Sprintf("%s:%s", k, v)
}

func (d *Docker) Build(ctx context.Context) error {
	return sh.Run(docker, build,
		file, d.DockerFile,
		tag, d.DockerTag,
		currentDir)

}

// NoCache pulls the docker images and discard caches.
// This is like a clean rebuild all for docker.
// Useful when debugging Dockerfile
func (d *Docker) NoCache(ctx context.Context) error {
	return sh.Run(docker, build,
		file, d.DockerFile,
		noCache,
		pull,
		tag, d.DockerTag,
		currentDir)
}

func (d *Docker) Save(ctx context.Context) error {
	return sh.Run(
		docker, save, d.DockerTag,
		output, d.AppDockerTar,
	)
}
