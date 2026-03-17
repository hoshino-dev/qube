package backend

import (
	"github.com/hoshino-dev/qube/internal/config"
	"github.com/hoshino-dev/qube/internal/registry"
)

type Backend interface {
	Up(cfg *config.QubeConfig, tools []registry.ResolvedPackage, services []registry.ResolvedPackage) error
	Down(projectName string) error
	Destroy(projectName string) error
	IsRunning(projectName string) (bool, error)
	Exec(projectName string, command []string) error
	Shell(projectName string) error
}
