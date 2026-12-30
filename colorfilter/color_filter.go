// Package colorfilter implements a modular camera that filters the output of an underlying camera and only keeps
// captured data if the vision service detects a certain color in the captured image.
package colorfilter

import (
	"context"
	"errors"
	"fmt"

	"go.viam.com/rdk/components/camera"
	"go.viam.com/rdk/data"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/pointcloud"
	"go.viam.com/rdk/resource"
	"go.viam.com/rdk/services/vision"
	"go.viam.com/rdk/spatialmath"
)

var (
	// Model is the full model definition.
	Model            = resource.NewModel("example", "camera", "colorfilter")
	errUnimplemented = errors.New("unimplemented")
)

func init() {
	resource.RegisterComponent(camera.API, Model,
		resource.Registration[camera.Camera, Config]{
			Constructor: newColorFilter,
		},
	)
}

// Config contains the name of the underlying camera and the name of the vision service to use.
type Config struct {
	ActualCam     string `json:"actual_cam"`
	VisionService string `json:"vision_service"`
}

// Validate checks the config and returns the camera and vision service as required dependencies.
func (cfg Config) Validate(path string) ([]string, []string, error) {
	if cfg.ActualCam == "" {
		return nil, nil, fmt.Errorf(`expected "actual_cam" attribute in %q`, path)
	}
	if cfg.VisionService == "" {
		return nil, nil, fmt.Errorf(`expected "vision_service" attribute in %q`, path)
	}
	return []string{cfg.ActualCam, cfg.VisionService}, nil, nil
}

// colorFilterCam wraps the underlying camera actualCam and only keeps the data captured on the actual camera if
// visionService detects a certain color in the captured image.
type colorFilterCam struct {
	resource.AlwaysRebuild
	resource.Named

	actualCam     camera.Camera
	visionService vision.Service
	logger        logging.Logger
}

func newColorFilter(ctx context.Context, deps resource.Dependencies, rawConf resource.Config, logger logging.Logger) (camera.Camera, error) {
	conf, err := resource.NativeConfig[Config](rawConf)
	if err != nil {
		return nil, err
	}

	actualCam, err := camera.FromProvider(deps, conf.ActualCam)
	if err != nil {
		return nil, fmt.Errorf("unable to get camera %v for colorfilter: %w", conf.ActualCam, err)
	}

	visionService, err := vision.FromProvider(deps, conf.VisionService)
	if err != nil {
		return nil, fmt.Errorf("unable to get vision service %v for colorfilter: %w", conf.VisionService, err)
	}

	return &colorFilterCam{
		Named:         rawConf.ResourceName().AsNamed(),
		actualCam:     actualCam,
		visionService: visionService,
		logger:        logger,
	}, nil
}

// Images returns images from the underlying camera, filtering based on the vision service when called by data management.
func (c *colorFilterCam) Images(
	ctx context.Context,
	filterSourceNames []string,
	extra map[string]interface{},
) ([]camera.NamedImage, resource.ResponseMetadata, error) {
	images, metadata, err := c.actualCam.Images(ctx, filterSourceNames, extra)
	if err != nil {
		return nil, resource.ResponseMetadata{}, fmt.Errorf("could not get images: %w", err)
	}

	if extra[data.FromDMString] != true {
		// If not called by the data management service, return images without filtering.
		return images, metadata, nil
	}

	if len(images) == 0 {
		return nil, resource.ResponseMetadata{}, data.ErrNoCaptureToStore
	}

	detections, err := c.visionService.Detections(ctx, &images[0], nil)
	if err != nil {
		return nil, resource.ResponseMetadata{}, fmt.Errorf("could not get detections: %w", err)
	}

	if len(detections) == 0 {
		return nil, resource.ResponseMetadata{}, data.ErrNoCaptureToStore
	}

	return images, metadata, nil
}

// NextPointCloud is not implemented.
func (c *colorFilterCam) NextPointCloud(ctx context.Context, extra map[string]interface{}) (pointcloud.PointCloud, error) {
	return nil, errUnimplemented
}

// Properties returns details about the underlying camera.
func (c *colorFilterCam) Properties(ctx context.Context) (camera.Properties, error) {
	return c.actualCam.Properties(ctx)
}

// Geometries returns the geometries of the underlying camera.
func (c *colorFilterCam) Geometries(ctx context.Context, extra map[string]interface{}) ([]spatialmath.Geometry, error) {
	return c.actualCam.Geometries(ctx, extra)
}

// DoCommand is not implemented.
func (c *colorFilterCam) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
	return nil, errUnimplemented
}

// Close does nothing. The underlying camera is managed by viam-server.
func (c *colorFilterCam) Close(ctx context.Context) error {
	return nil
}
