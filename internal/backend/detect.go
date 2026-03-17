package backend

import (
	"fmt"
	"os/exec"

	"github.com/kantahoshino/qube/internal/backend/docker"
)

func Detect() (Backend, error) {
	if _, err := exec.LookPath("docker"); err == nil {
		return docker.New()
	}
	return nil, fmt.Errorf("no supported backend found: install docker")
}
