// Package gallery shares the read-only, precomputed image metadata.
package gallery

import (
	"encoding/json"
	"os"
	"sync"

	"github.com/hfiorillo/site/models"
	"github.com/hfiorillo/site/paths"
)

var Load = sync.OnceValues(func() ([]models.GalleryYear, error) {
	data, err := os.ReadFile(paths.GalleryManifest)
	if err != nil {
		return nil, err
	}
	var years []models.GalleryYear
	err = json.Unmarshal(data, &years)
	return years, err
})

// Rendering still works before the first gallery build or while adding photos.
var Photos = sync.OnceValue(func() map[string]models.GalleryPhoto {
	photos := make(map[string]models.GalleryPhoto)
	years, err := Load()
	if err == nil {
		for _, group := range years {
			for _, photo := range group.Photos {
				photos[photo.Original] = photo
			}
		}
	}
	return photos
})
