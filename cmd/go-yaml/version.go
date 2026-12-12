package main

import (
	"fmt"
	"runtime/debug"
)

var buildCLIVersion, buildLibraryVersion string

func moduleVersion(module debug.Module) string {
	if module.Replace != nil {
		return moduleVersion(*module.Replace)
	}
	if module.Version == "" {
		return "(devel)"
	}
	return module.Version
}

func versions(info *debug.BuildInfo) (string, string) {
	cli, library := "(devel)", "(devel)"
	if info != nil {
		cli = moduleVersion(info.Main)
		for _, dep := range info.Deps {
			if dep.Path == "go.yaml.in/yaml/v4" {
				library = moduleVersion(*dep)
			}
		}
	}
	return cli, library
}

func currentVersions() (string, string) {
	info, _ := debug.ReadBuildInfo()
	cli, library := versions(info)
	if buildCLIVersion != "" {
		cli = buildCLIVersion
	}
	if buildLibraryVersion != "" {
		library = buildLibraryVersion
	}
	return cli, library
}

func versionText() string {
	cli, library := currentVersions()
	return fmt.Sprintf("go-yaml CLI: %s\ngo-yaml library: %s", cli, library)
}
