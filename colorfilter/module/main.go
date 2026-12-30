// Package main is a module which serves the colorfilter camera model.
package main

import (
	"github.com/viam-labs/modular-filter-examples/colorfilter"

	"go.viam.com/rdk/components/camera"
	"go.viam.com/rdk/module"
	"go.viam.com/rdk/resource"
)

func main() {
	module.ModularMain(resource.APIModel{API: camera.API, Model: colorfilter.Model})
}
