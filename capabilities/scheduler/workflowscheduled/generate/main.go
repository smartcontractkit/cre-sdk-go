package main

import (
	"github.com/smartcontractkit/chainlink-protos/cre/go/installer/pkg"
	"github.com/smartcontractkit/cre-sdk-go/generator/protos"
)

func main() {
	gen, err := protos.NewGeneratorAndInstallToolsForCapability()
	if err != nil {
		panic(err)
	}
	if err := gen.Generate(&pkg.CapabilityConfig{
		Category:     "scheduler",
		Pkg:          "workflowscheduled",
		MajorVersion: 1,
		Files:        []string{"trigger.proto"},
	}); err != nil {
		panic(err)
	}
}
