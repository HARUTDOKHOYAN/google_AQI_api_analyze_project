package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/aircase/api-service/internal/model"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// airQualityIngester fetches and persists an air-quality reading for a position.
type airQualityIngester interface {
	Ingest(ctx context.Context, userID bson.ObjectID, lat, lon float64) (*model.AirQuality, error)
}

// weatherIngester fetches and persists a weather reading for a position.
type weatherIngester interface {
	Ingest(ctx context.Context, userID bson.ObjectID, lat, lon float64) (*model.Weather, error)
}

// routeIngester fetches and persists a route between two positions.
type routeIngester interface {
	Ingest(ctx context.Context, userID bson.ObjectID, originLat, originLon, destLat, destLon float64) (*model.Route, error)
}

// locationIngester validates an address and persists a location record.
type locationIngester interface {
	Ingest(ctx context.Context, userID bson.ObjectID, addressLines []string, gpsLat, gpsLon float64) (*model.Location, error)
}

// environmentalIngester fetches and persists an environmental-context snapshot.
type environmentalIngester interface {
	Ingest(ctx context.Context, userID bson.ObjectID, lat, lon float64) (*model.EnvironmentalContext, error)
}

// IngestHandler triggers fetch-then-persist ingestion from the external APIs.
type IngestHandler struct {
	airQuality    airQualityIngester
	weather       weatherIngester
	route         routeIngester
	location      locationIngester
	environmental environmentalIngester
}

// NewIngestHandler builds an IngestHandler.
func NewIngestHandler(
	aq airQualityIngester,
	w weatherIngester,
	route routeIngester,
	loc locationIngester,
	env environmentalIngester,
) *IngestHandler {
	return &IngestHandler{
		airQuality:    aq,
		weather:       w,
		route:         route,
		location:      loc,
		environmental: env,
	}
}

// IngestAirQuality fetches the current air quality at the given position and stores it.
//
// @Summary      Ingest air quality
// @Description  Fetches current air quality at (lat, lon) from the Google Air Quality API and stores it.
// @Tags         ingest
// @Produce      json
// @Security     BearerAuth
// @Param        lat  query     number  true  "Latitude"
// @Param        lon  query     number  true  "Longitude"
// @Success      201  {object}  model.AirQuality
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      502  {object}  map[string]string
// @Router       /api/v1/ingest/air-quality [post]
func (h *IngestHandler) IngestAirQuality(c *gin.Context) {
	uid, ok := userIDFromContext(c)
	if !ok {
		return
	}
	lat, lon, ok := parseLatLon(c)
	if !ok {
		return
	}

	doc, err := h.airQuality.Ingest(c.Request.Context(), uid, lat, lon)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not ingest air quality: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, doc)
}

// IngestWeather fetches the current weather at the given position and stores it.
//
// @Summary      Ingest weather
// @Description  Fetches current weather at (lat, lon) from the Google Weather API and stores it.
// @Tags         ingest
// @Produce      json
// @Security     BearerAuth
// @Param        lat  query     number  true  "Latitude"
// @Param        lon  query     number  true  "Longitude"
// @Success      201  {object}  model.Weather
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      502  {object}  map[string]string
// @Router       /api/v1/ingest/weather [post]
func (h *IngestHandler) IngestWeather(c *gin.Context) {
	uid, ok := userIDFromContext(c)
	if !ok {
		return
	}
	lat, lon, ok := parseLatLon(c)
	if !ok {
		return
	}

	doc, err := h.weather.Ingest(c.Request.Context(), uid, lat, lon)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not ingest weather: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, doc)
}

// IngestRoute computes a route between origin and destination and stores it.
//
// @Summary      Ingest route
// @Description  Computes a route (Routes API) between origin and destination and stores it, with derived metrics.
// @Tags         ingest
// @Produce      json
// @Security     BearerAuth
// @Param        origin_lat  query     number  true  "Origin latitude"
// @Param        origin_lon  query     number  true  "Origin longitude"
// @Param        dest_lat    query     number  true  "Destination latitude"
// @Param        dest_lon    query     number  true  "Destination longitude"
// @Success      201  {object}  model.Route
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      502  {object}  map[string]string
// @Router       /api/v1/ingest/route [post]
func (h *IngestHandler) IngestRoute(c *gin.Context) {
	uid, ok := userIDFromContext(c)
	if !ok {
		return
	}
	oLat, oLon, ok := parseLatLonNamed(c, "origin_lat", "origin_lon")
	if !ok {
		return
	}
	dLat, dLon, ok := parseLatLonNamed(c, "dest_lat", "dest_lon")
	if !ok {
		return
	}

	doc, err := h.route.Ingest(c.Request.Context(), uid, oLat, oLon, dLat, dLon)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not ingest route: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, doc)
}

// locationRequest is the body for location ingestion.
type locationRequest struct {
	AddressLines []string `json:"address_lines" binding:"required,min=1"`
	GPSLat       float64  `json:"gps_lat"`
	GPSLon       float64  `json:"gps_lon"`
}

// IngestLocation validates an address and stores a location record.
//
// @Summary      Ingest location
// @Description  Validates an address (Address Validation API), resolves a position, and stores a location record.
// @Tags         ingest
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      locationRequest  true  "Address lines and optional device GPS"
// @Success      201  {object}  model.Location
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      502  {object}  map[string]string
// @Router       /api/v1/ingest/location [post]
func (h *IngestHandler) IngestLocation(c *gin.Context) {
	uid, ok := userIDFromContext(c)
	if !ok {
		return
	}
	var req locationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	doc, err := h.location.Ingest(c.Request.Context(), uid, req.AddressLines, req.GPSLat, req.GPSLon)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not ingest location: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, doc)
}

// IngestEnvironmental fetches the environmental context at a position and stores it.
//
// @Summary      Ingest environmental context
// @Description  Fetches nearby land-use counts and proximity metrics (Places/Aggregate/Street View) at (lat, lon) and stores them.
// @Tags         ingest
// @Produce      json
// @Security     BearerAuth
// @Param        lat  query     number  true  "Latitude"
// @Param        lon  query     number  true  "Longitude"
// @Success      201  {object}  model.EnvironmentalContext
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      502  {object}  map[string]string
// @Router       /api/v1/ingest/environmental [post]
func (h *IngestHandler) IngestEnvironmental(c *gin.Context) {
	uid, ok := userIDFromContext(c)
	if !ok {
		return
	}
	lat, lon, ok := parseLatLon(c)
	if !ok {
		return
	}

	doc, err := h.environmental.Ingest(c.Request.Context(), uid, lat, lon)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not ingest environmental context: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, doc)
}

// parseLatLon reads and validates the lat/lon query parameters, writing a 400
// and returning ok=false when either is missing or out of range.
func parseLatLon(c *gin.Context) (lat, lon float64, ok bool) {
	return parseLatLonNamed(c, "lat", "lon")
}

// userIDFromContext reads the authenticated user's id (set by JWTMiddleware as a
// hex string) and parses it to an ObjectID. It writes a 401 and returns ok=false
// when the id is absent or malformed — a safety net, since these routes already
// sit behind the JWT middleware.
func userIDFromContext(c *gin.Context) (bson.ObjectID, bool) {
	id, err := bson.ObjectIDFromHex(c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user identity"})
		return bson.ObjectID{}, false
	}
	return id, true
}

// parseLatLonNamed validates a lat/lon pair read from the named query parameters.
func parseLatLonNamed(c *gin.Context, latKey, lonKey string) (lat, lon float64, ok bool) {
	lat, err := strconv.ParseFloat(c.Query(latKey), 64)
	if err != nil || lat < -90 || lat > 90 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or missing '" + latKey + "' (-90..90)"})
		return 0, 0, false
	}
	lon, err = strconv.ParseFloat(c.Query(lonKey), 64)
	if err != nil || lon < -180 || lon > 180 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or missing '" + lonKey + "' (-180..180)"})
		return 0, 0, false
	}
	return lat, lon, true
}
