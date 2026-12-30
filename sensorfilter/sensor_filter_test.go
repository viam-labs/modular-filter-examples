package sensorfilter

import (
	"context"
	"errors"
	"testing"

	"go.viam.com/rdk/components/sensor"
	"go.viam.com/rdk/data"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/resource"
	"go.viam.com/rdk/testutils/inject"
)

func TestReadings(t *testing.T) {
	ctx := context.Background()
	dist := 1.0
	actual := inject.NewSensor("actual")
	actual.ReadingsFunc = func(context.Context, map[string]interface{}) (map[string]interface{}, error) {
		return map[string]interface{}{"distance": dist}, nil
	}
	conf := resource.Config{
		Name: "filter", API: sensor.API, Model: Model,
		ConvertedAttributes: Config{ActualSensor: "actual"},
	}
	s, err := newSensor(ctx, resource.Dependencies{sensor.Named("actual"): actual}, conf, logging.NewTestLogger(t))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.Readings(ctx, data.FromDMExtraMap); err != nil {
		t.Fatalf("first capture should be stored, got %v", err)
	}
	dist = 1.05
	if _, err := s.Readings(ctx, data.FromDMExtraMap); !errors.Is(err, data.ErrNoCaptureToStore) {
		t.Fatalf("small change should be skipped, got %v", err)
	}
	if _, err := s.Readings(ctx, nil); err != nil {
		t.Fatalf("non-data-management call should not filter, got %v", err)
	}
	dist = 1.5
	if _, err := s.Readings(ctx, data.FromDMExtraMap); err != nil {
		t.Fatalf("large change should be stored, got %v", err)
	}
}
