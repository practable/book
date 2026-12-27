package cmd

import (
	"testing"
	"time"

	"github.com/practable/book/internal/client/models"
	"github.com/practable/book/internal/convert"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManifestExportRoundTrip(t *testing.T) {
	manifest := &models.Manifest{
		Policies: map[string]models.Policy{
			"example": {
				BookAhead:        "2h",
				EnforceBookAhead: true,
				DisplayGuides:    []string{"short"},
			},
		},
	}

	for _, format := range []string{"yaml", "yml", "json"} {
		t.Run(format, func(t *testing.T) {
			data, err := marshalManifest(manifest, format)
			require.NoError(t, err)

			parse := convert.YAMLToManifests
			if format == "json" {
				parse = convert.JSONToManifests
			}
			client, store, err := parse(data)
			require.NoError(t, err)
			assert.Equal(t, manifest.Policies, client.Policies)
			assert.Equal(t, 2*time.Hour, store.Policies["example"].BookAhead)
			assert.True(t, store.Policies["example"].EnforceBookAhead)
		})
	}
}
