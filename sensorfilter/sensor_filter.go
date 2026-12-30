// Package sensorfilter implements a modular component that filters the output of an underlying ultrasonic sensor
// and only keeps captured data if there is a significant change in readings.
package sensorfilter

import (
	"context"
	"fmt"
	"math"
	"sync"

	"go.viam.com/rdk/components/sensor"
	"go.viam.com/rdk/data"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/resource"
)

// Model is the full model definition.
var Model = resource.NewModel("example", "sensor", "sensorfilter")

// Change threshold is 0.1 meters.
var threshold = 0.1

func init() {
	resource.RegisterComponent(sensor.API, Model,
		resource.Registration[sensor.Sensor, Config]{
			Constructor: newSensor,
		},
	)
}

// Config contains the name of the underlying sensor.
type Config struct {
	ActualSensor string `json:"actual_sensor"`
}

// Validate checks the config and returns the underlying sensor as a required dependency.
func (cfg Config) Validate(path string) ([]string, []string, error) {
	if cfg.ActualSensor == "" {
		return nil, nil, fmt.Errorf(`expected "actual_sensor" attribute in %q`, path)
	}
	return []string{cfg.ActualSensor}, nil, nil
}

// filterSensor wraps the underlying sensor actualSensor and only keeps the data captured on the actual sensor if the
// current reading is significantly different from the previously captured reading.
type filterSensor struct {
	resource.AlwaysRebuild
	resource.Named

	actualSensor sensor.Sensor
	logger       logging.Logger

	mu           sync.Mutex
	prevReadings map[string]interface{}
}

func newSensor(ctx context.Context, deps resource.Dependencies, rawConf resource.Config, logger logging.Logger) (sensor.Sensor, error) {
	conf, err := resource.NativeConfig[Config](rawConf)
	if err != nil {
		return nil, err
	}

	actualSensor, err := sensor.FromProvider(deps, conf.ActualSensor)
	if err != nil {
		return nil, fmt.Errorf("unable to get sensor %v for sensorfilter: %w", conf.ActualSensor, err)
	}

	return &filterSensor{
		Named:        rawConf.ResourceName().AsNamed(),
		actualSensor: actualSensor,
		logger:       logger,
	}, nil
}

func delta(curr, prev map[string]interface{}, logger logging.Logger) float64 {
	currDist, ok := curr["distance"].(float64)
	if !ok {
		logger.Errorw("sensor's current distance reading is not of type float", "currReading", curr)
		return 0
	}
	prevDist, ok := prev["distance"].(float64)
	if !ok {
		logger.Errorw("sensor's previous distance reading is not of type float", "prevReading", prev)
		return 0
	}
	return math.Abs(currDist - prevDist)
}

// Readings returns data from the underlying sensor, filtering out small changes when called by data management.
func (s *filterSensor) Readings(ctx context.Context, extra map[string]interface{}) (map[string]interface{}, error) {
	if extra[data.FromDMString] != true {
		// If not called by the data management service, return the underlying sensor's readings without filtering.
		return s.actualSensor.Readings(ctx, extra)
	}
	readings, err := s.actualSensor.Readings(ctx, extra)
	if err != nil {
		return nil, fmt.Errorf("could not get next reading from sensor: %w", err)
	}

	// Only return captured readings if they are significantly different from the previously stored readings.
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prevReadings == nil || delta(readings, s.prevReadings, s.logger) > threshold {
		s.prevReadings = readings
		return readings, nil
	}
	return nil, data.ErrNoCaptureToStore
}

// DoCommand is not implemented.
func (s *filterSensor) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
	return nil, resource.ErrDoUnimplemented
}

// Close does nothing. The underlying sensor is managed by viam-server.
func (s *filterSensor) Close(ctx context.Context) error {
	return nil
}
