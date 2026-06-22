package google

import "context"

// PlacesLocation is a single place coordinate returned by the Places API (New).
type PlacesLocation struct {
	Latitude  float64
	Longitude float64
}

// PlacesTextResult is the cleaned response of a Places searchText query used as
// a count proxy for types with no native category. Count is len(Locations).
type PlacesTextResult struct {
	Count     int
	Locations []PlacesLocation
}

// PlacesNearbyResult is the cleaned response of a Places searchNearby query,
// used to derive nearest-feature proximity.
type PlacesNearbyResult struct {
	Locations []PlacesLocation
}

// placesResponse mirrors the searchText / searchNearby response shape.
type placesResponse struct {
	Places []struct {
		ID       string `json:"id"`
		Location struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"location"`
	} `json:"places"`
}

// SearchText runs a Places (New) Text Search biased to a circle around (lat, lon)
// and returns the matching place locations. The count proxy is len(places).
func (c *Client) SearchText(ctx context.Context, query string, lat, lon, radiusMeters float64) (*PlacesTextResult, error) {
	reqBody := map[string]any{
		"textQuery": query,
		"locationBias": map[string]any{
			"circle": map[string]any{
				"center": map[string]float64{"latitude": lat, "longitude": lon},
				"radius": radiusMeters,
			},
		},
	}

	headers := map[string]string{
		"X-Goog-Api-Key":   c.apiKey,
		"X-Goog-FieldMask": "places.id,places.location",
	}

	var resp placesResponse
	url := c.keyedURL(placesBase, "/places:searchText")
	if err := c.postJSON(ctx, url, reqBody, headers, &resp); err != nil {
		return nil, err
	}

	out := &PlacesTextResult{
		Count:     len(resp.Places),
		Locations: placesLocations(resp),
	}
	return out, nil
}

// SearchNearby runs a Places (New) Nearby Search restricted to a circle around
// (lat, lon) for the given includedTypes and returns the matching locations.
func (c *Client) SearchNearby(ctx context.Context, includedTypes []string, lat, lon, radiusMeters float64) (*PlacesNearbyResult, error) {
	reqBody := map[string]any{
		"includedTypes":  includedTypes,
		"maxResultCount": 20,
		"locationRestriction": map[string]any{
			"circle": map[string]any{
				"center": map[string]float64{"latitude": lat, "longitude": lon},
				"radius": radiusMeters,
			},
		},
	}

	headers := map[string]string{
		"X-Goog-Api-Key":   c.apiKey,
		"X-Goog-FieldMask": "places.location",
	}

	var resp placesResponse
	url := c.keyedURL(placesBase, "/places:searchNearby")
	if err := c.postJSON(ctx, url, reqBody, headers, &resp); err != nil {
		return nil, err
	}

	return &PlacesNearbyResult{Locations: placesLocations(resp)}, nil
}

// placesLocations extracts the place coordinates from a decoded Places response.
func placesLocations(resp placesResponse) []PlacesLocation {
	locs := make([]PlacesLocation, 0, len(resp.Places))
	for _, p := range resp.Places {
		locs = append(locs, PlacesLocation{
			Latitude:  p.Location.Latitude,
			Longitude: p.Location.Longitude,
		})
	}
	return locs
}
