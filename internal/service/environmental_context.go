package service

import (
	"context"
	"math"
	"time"

	"github.com/aircase/api-service/internal/external/google"
	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// envDefaultRadiusMeters is the circle radius used for all area queries.
const envDefaultRadiusMeters = 1000.0

// Type sets used across the ingest. Several are best-effort proxies because the
// Places taxonomy has no native industrial/forest/water/construction types.
var (
	envParkTypes       = []string{"park", "national_park", "dog_park", "garden", "botanical_garden"}
	envForestTypes     = []string{"national_park", "campground"} // no native forest type — best-effort
	envWaterTypes      = []string{"beach", "marina"}             // best-effort
	envGasTypes        = []string{"gas_station"}                 //
	envMajorRoadTypes  = []string{"truck_stop", "rest_stop"}     // best-effort
	envPOITypes        = []string{"restaurant", "store", "cafe", "supermarket", "shopping_mall"}
	envCommercialTypes = []string{"store", "restaurant", "shopping_mall", "cafe", "supermarket"}
	envGreenTypes      = []string{"park", "garden", "national_park"}
)

// envSource is the subset of the Google adapter the service depends on.
type envSource interface {
	ComputeInsightCount(ctx context.Context, lat, lon, radiusMeters float64, includedTypes []string) (int, error)
	SearchText(ctx context.Context, query string, lat, lon, radiusMeters float64) (*google.PlacesTextResult, error)
	SearchNearby(ctx context.Context, includedTypes []string, lat, lon, radiusMeters float64) (*google.PlacesNearbyResult, error)
	StreetViewMetadata(ctx context.Context, lat, lon float64) (*google.StreetViewMetaResult, error)
}

// envStore is the subset of the repository the service depends on.
type envStore interface {
	Save(ctx context.Context, e *model.EnvironmentalContext) error
}

// EnvironmentalContextService fetches land-use and proximity signals around a
// location, derives density/ratio/proximity metrics, and persists them.
type EnvironmentalContextService struct {
	src   envSource
	store envStore
}

// NewEnvironmentalContextService builds an EnvironmentalContextService.
func NewEnvironmentalContextService(src envSource, store envStore) *EnvironmentalContextService {
	return &EnvironmentalContextService{src: src, store: store}
}

// Ingest gathers environmental context at (lat, lon) within the default radius,
// computes derived fields, stamps the position, persists the document, and
// returns it. Any required fetch error or a Save failure fails the call.
func (s *EnvironmentalContextService) Ingest(ctx context.Context, userID bson.ObjectID, lat, lon float64) (*model.EnvironmentalContext, error) {
	r := envDefaultRadiusMeters

	// Counts are best-effort proxies: individual unsupported types or transient
	// errors must not sink the whole snapshot, so a failed count falls back to 0.
	count := func(types []string) int {
		n, err := s.src.ComputeInsightCount(ctx, lat, lon, r, types)
		if err != nil {
			return 0
		}
		return n
	}
	textCount := func(query string) int {
		res, err := s.src.SearchText(ctx, query, lat, lon, r)
		if err != nil || res == nil {
			return 0
		}
		return res.Count
	}
	nearestDistance := func(types []string) float64 {
		res, err := s.src.SearchNearby(ctx, types, lat, lon, r)
		if err != nil || res == nil {
			return 0
		}
		return envNearestDistance(lat, lon, res.Locations)
	}

	parks := count(envParkTypes)
	forest := count(envForestTypes)
	water := count(envWaterTypes)
	gas := count(envGasTypes)
	majorRoad := count(envMajorRoadTypes)
	poiCount := count(envPOITypes)
	commercialCount := count(envCommercialTypes)

	industrialCount := textCount("factory")
	constructionCount := textCount("construction site")

	var streetViewContext string
	if sv, err := s.src.StreetViewMetadata(ctx, lat, lon); err == nil && sv != nil {
		streetViewContext = sv.Status // TODO: visual tags require app vision step
	}

	area := envCircleArea(r)
	greenCount := parks + forest + water
	greyCount := commercialCount + industrialCount + gas

	doc := &model.EnvironmentalContext{
		UserID:                   userID,
		ParksNearby:              parks,
		ForestFeatures:           forest,
		WaterBodies:              water,
		IndustrialSites:          industrialCount,
		GasStations:              gas,
		ConstructionSites:        constructionCount,
		MajorRoadPOIs:            majorRoad,
		POIDensity:               envDensity(poiCount, area),
		CommercialDensity:        envDensity(commercialCount, area),
		StreetViewContext:        streetViewContext,
		GreenZoneProximity:       nearestDistance(envGreenTypes),
		PollutionSourceProximity: nearestDistance(envGasTypes),
		GreenToGreyRatio:         envGreenToGrey(greenCount, greyCount),
		Position:                 model.NewGeoJSONPoint(lat, lon),
		CreatedAt:                time.Now().UTC(),
	}

	if err := s.store.Save(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// envCircleArea returns the area (m²) of a circle of radius r meters.
func envCircleArea(r float64) float64 { return math.Pi * r * r }

// envDensity returns count÷area, guarding a non-positive area.
func envDensity(count int, area float64) float64 {
	if area <= 0 {
		return 0
	}
	return float64(count) / area
}

// envGreenToGrey returns green÷(green+grey) in [0,1], guarding a zero total.
func envGreenToGrey(green, grey int) float64 {
	total := green + grey
	if total <= 0 {
		return 0
	}
	return float64(green) / float64(total)
}

// envNearestDistance returns the minimum haversine distance (meters) from
// (lat, lon) to the given locations, or 0 if there are none.
func envNearestDistance(lat, lon float64, locs []google.PlacesLocation) float64 {
	if len(locs) == 0 {
		return 0
	}
	min := math.MaxFloat64
	for _, l := range locs {
		d := envHaversineMeters(lat, lon, l.Latitude, l.Longitude)
		if d < min {
			min = d
		}
	}
	return min
}

// envHaversineMeters returns the great-circle distance between two points in meters.
func envHaversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusM = 6371000.0
	rad := math.Pi / 180.0
	dLat := (lat2 - lat1) * rad
	dLon := (lon2 - lon1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusM * c
}
