package dckr

import (
	"fmt"
	"path"

	"github.com/magefile/mage/sh"
)

const (
	docker      = "docker"
	build       = "build"
	save        = "save"
	fileFlag    = "--file"
	dockerFile  = "docker/Dockerfile"
	tagFlag     = "--tag"
	currentDir  = "."
	noCacheFlag = "--no-cache"
	pullFlag    = "--pull"
	outputFlag  = "--output"
)

func ColonFP(k, v string) string {
	return fmt.Sprintf("%s:%s", k, v)
}

type Docker struct {
	DockerFile   string
	DockerTag    string
	AppDockerTar string
}

func NewDocker(dockerfile string, buildDir string, appName string) *Docker {
	return &Docker{
		DockerFile:   "docker/Dockerfile",
		DockerTag:    colonFP(appName, "latest"),
		AppDockerTar: path.Join(buildDir, fmt.Sprintf("%s.tar", appName)),
	}
}

func colonFP(k, v string) string {
	return fmt.Sprintf("%s:%s", k, v)
}

func (d *Docker) Build() error {
	return sh.Run(docker, build,
		fileFlag, d.DockerFile,
		tagFlag, d.DockerTag,
		currentDir)

}

// NoCache pulls the docker images and discard caches.
// This is like a clean rebuild all for docker.
// Useful when debugging Dockerfile
func (d *Docker) NoCache() error {
	return sh.Run(docker, build,
		fileFlag, d.DockerFile,
		noCacheFlag,
		pullFlag,
		tagFlag, d.DockerTag,
		currentDir)
}

// SaveImageToTar save the image with the tag to the tar file.
func (d *Docker) SaveImageToTar() error {
	return sh.Run(
		docker, save, d.DockerTag,
		outputFlag, d.AppDockerTar,
	)
}
