package colorfilter

import (
	"context"
	"errors"
	"image"
	"testing"

	"go.viam.com/rdk/components/camera"
	"go.viam.com/rdk/data"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/resource"
	"go.viam.com/rdk/services/vision"
	"go.viam.com/rdk/testutils/inject"
	"go.viam.com/rdk/vision/objectdetection"
)

func newTestFilter(t *testing.T, detections []objectdetection.Detection) camera.Camera {
	t.Helper()
	img, err := camera.NamedImageFromImage(image.NewRGBA(image.Rect(0, 0, 4, 4)), "color", "", data.Annotations{})
	if err != nil {
		t.Fatal(err)
	}
	cam := inject.NewCamera("actual")
	cam.ImagesFunc = func(context.Context, []string, map[string]interface{}) ([]camera.NamedImage, resource.ResponseMetadata, error) {
		return []camera.NamedImage{img}, resource.ResponseMetadata{}, nil
	}
	vis := inject.NewVisionService("detector")
	vis.DetectionsFunc = func(context.Context, *camera.NamedImage, map[string]interface{}) ([]objectdetection.Detection, error) {
		return detections, nil
	}
	deps := resource.Dependencies{camera.Named("actual"): cam, vision.Named("detector"): vis}
	conf := resource.Config{
		Name: "filter", API: camera.API, Model: Model,
		ConvertedAttributes: Config{ActualCam: "actual", VisionService: "detector"},
	}
	c, err := newColorFilter(context.Background(), deps, conf, logging.NewTestLogger(t))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestImages(t *testing.T) {
	ctx := context.Background()
	hit := []objectdetection.Detection{objectdetection.NewDetection(image.Rect(0, 0, 4, 4), image.Rect(0, 0, 2, 2), 1, "color")}

	t.Run("not called by data management returns images", func(t *testing.T) {
		imgs, _, err := newTestFilter(t, nil).Images(ctx, nil, nil)
		if err != nil || len(imgs) != 1 {
			t.Fatalf("got %d images, err %v", len(imgs), err)
		}
	})
	t.Run("data management with no detections skips capture", func(t *testing.T) {
		_, _, err := newTestFilter(t, nil).Images(ctx, nil, data.FromDMExtraMap)
		if !errors.Is(err, data.ErrNoCaptureToStore) {
			t.Fatalf("expected ErrNoCaptureToStore, got %v", err)
		}
	})
	t.Run("data management with a detection returns images", func(t *testing.T) {
		imgs, _, err := newTestFilter(t, hit).Images(ctx, nil, data.FromDMExtraMap)
		if err != nil || len(imgs) != 1 {
			t.Fatalf("got %d images, err %v", len(imgs), err)
		}
	})
}

func TestValidate(t *testing.T) {
	if _, _, err := (Config{ActualCam: "actual"}).Validate("path"); err == nil {
		t.Fatal("expected error for missing vision_service")
	}
	req, _, err := (Config{ActualCam: "actual", VisionService: "detector"}).Validate("path")
	if err != nil || len(req) != 2 {
		t.Fatalf("got %v, %v", req, err)
	}
}
