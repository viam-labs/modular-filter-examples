// Package main is a module which serves the sensorfilter sensor model.
package main

import (
	"github.com/viam-labs/modular-filter-examples/sensorfilter"

	"go.viam.com/rdk/components/sensor"
	"go.viam.com/rdk/module"
	"go.viam.com/rdk/resource"
)

func main() {
	module.ModularMain(resource.APIModel{API: sensor.API, Model: sensorfilter.Model})
}
