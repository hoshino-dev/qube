package registry

import (
	"fmt"
	"strings"
)

type PackageType string

const (
	PackageTool    PackageType = "tool"
	PackageService PackageType = "service"
)

type PackageInfo struct {
	Name        string
	Type        PackageType
	DefaultPort int
	EnvVars     map[string]string
	DockerImage string
}

type ResolvedPackage struct {
	PackageInfo
	Port int
}

var knownPackages = map[string]PackageInfo{
	// Tools
	"go": {
		Name:        "go",
		Type:        PackageTool,
		DockerImage: "golang:latest",
	},
	"node": {
		Name:        "node",
		Type:        PackageTool,
		DockerImage: "node:lts",
	},
	"python": {
		Name:        "python",
		Type:        PackageTool,
		DockerImage: "python:3",
	},
	"rust": {
		Name:        "rust",
		Type:        PackageTool,
		DockerImage: "rust:latest",
	},
	"protoc": {
		Name:        "protoc",
		Type:        PackageTool,
		DockerImage: "namely/protoc-all:latest",
	},
	"golangci-lint": {
		Name:        "golangci-lint",
		Type:        PackageTool,
		DockerImage: "golangci/golangci-lint:latest",
	},
	"pnpm": {
		Name:        "pnpm",
		Type:        PackageTool,
		DockerImage: "node:lts",
	},

	// Services
	"postgres": {
		Name:        "postgres",
		Type:        PackageService,
		DefaultPort: 5432,
		EnvVars: map[string]string{
			"POSTGRES_HOST":     "localhost",
			"POSTGRES_PORT":     "5432",
			"POSTGRES_USER":     "qube",
			"POSTGRES_PASSWORD": "qube",
			"POSTGRES_DB":       "qube",
			"DATABASE_URL":      "postgres://qube:qube@localhost:5432/qube?sslmode=disable",
		},
		DockerImage: "postgres:16",
	},
	"mysql": {
		Name:        "mysql",
		Type:        PackageService,
		DefaultPort: 3306,
		EnvVars: map[string]string{
			"MYSQL_HOST":          "localhost",
			"MYSQL_PORT":          "3306",
			"MYSQL_USER":          "qube",
			"MYSQL_PASSWORD":      "qube",
			"MYSQL_DATABASE":      "qube",
			"MYSQL_ROOT_PASSWORD": "qube",
			"DATABASE_URL":        "mysql://qube:qube@localhost:3306/qube",
		},
		DockerImage: "mysql:8",
	},
	"redis": {
		Name:        "redis",
		Type:        PackageService,
		DefaultPort: 6379,
		EnvVars: map[string]string{
			"REDIS_HOST": "localhost",
			"REDIS_PORT": "6379",
			"REDIS_URL":  "redis://localhost:6379",
		},
		DockerImage: "redis:7",
	},
	"mongo": {
		Name:        "mongo",
		Type:        PackageService,
		DefaultPort: 27017,
		EnvVars: map[string]string{
			"MONGO_HOST":     "localhost",
			"MONGO_PORT":     "27017",
			"MONGO_USER":     "qube",
			"MONGO_PASSWORD": "qube",
			"MONGO_URL":      "mongodb://qube:qube@localhost:27017",
		},
		DockerImage: "mongo:7",
	},
}

func Lookup(name string) (*PackageInfo, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	info, ok := knownPackages[name]
	if !ok {
		return nil, fmt.Errorf("unknown package: %s", name)
	}
	return &info, nil
}

func Resolve(packages []string) (tools []ResolvedPackage, services []ResolvedPackage, err error) {
	for _, name := range packages {
		info, lookupErr := Lookup(name)
		if lookupErr != nil {
			return nil, nil, lookupErr
		}
		resolved := ResolvedPackage{
			PackageInfo: *info,
			Port:        info.DefaultPort,
		}
		switch info.Type {
		case PackageTool:
			tools = append(tools, resolved)
		case PackageService:
			services = append(services, resolved)
		}
	}
	return tools, services, nil
}

func Search(query string) []PackageInfo {
	query = strings.ToLower(strings.TrimSpace(query))
	var results []PackageInfo
	for _, info := range knownPackages {
		if strings.Contains(strings.ToLower(info.Name), query) {
			results = append(results, info)
		}
	}
	return results
}

func All() []PackageInfo {
	var all []PackageInfo
	for _, info := range knownPackages {
		all = append(all, info)
	}
	return all
}
