package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"parking/internal/models"
)

// A parking section within this distance of the address counts as the zone of the address.
const addressMatchDistanceMeters = 60.0

const maxAddressMatches = 5

var errAddressNotFound = errors.New("address not found")

type mapPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type geocodedAddress struct {
	Point       mapPoint
	DisplayName string
}

type AddressGeocoder interface {
	GeocodeAddress(query string) (geocodedAddress, error)
}

// NominatimGeocoder finds addresses in Novi Sad with the OpenStreetMap Nominatim service.
// Nominatim allows one request per second, so requests are spaced out and results are cached.
type NominatimGeocoder struct {
	baseURL     string
	httpClient  *http.Client
	mu          sync.Mutex
	lastRequest time.Time
	cache       map[string]geocodedAddress
}

func NewNominatimGeocoder(baseURL string) *NominatimGeocoder {
	return &NominatimGeocoder{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 10 * time.Second},
		cache:      map[string]geocodedAddress{},
	}
}

func (g *NominatimGeocoder) GeocodeAddress(query string) (geocodedAddress, error) {
	key := strings.ToLower(query)
	g.mu.Lock()
	defer g.mu.Unlock()
	if address, found := g.cache[key]; found {
		return address, nil
	}

	if delay := time.Second - time.Since(g.lastRequest); delay > 0 {
		time.Sleep(delay)
	}
	parameters := url.Values{
		"q":            {query + ", Novi Sad"},
		"format":       {"jsonv2"},
		"limit":        {"1"},
		"countrycodes": {"rs"},
		// Novi Sad and Petrovaradin only.
		"viewbox": {"19.77,45.30,19.90,45.225"},
		"bounded": {"1"},
	}
	request, err := http.NewRequest(http.MethodGet, g.baseURL+"/search?"+parameters.Encode(), nil)
	if err != nil {
		return geocodedAddress{}, err
	}
	request.Header.Set("User-Agent", "online-parking-sep/1.0")
	g.lastRequest = time.Now()
	response, err := g.httpClient.Do(request)
	if err != nil {
		return geocodedAddress{}, fmt.Errorf("geocode address request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return geocodedAddress{}, fmt.Errorf("geocode address request returned %s", response.Status)
	}

	var results []struct {
		Lat         string `json:"lat"`
		Lon         string `json:"lon"`
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(response.Body).Decode(&results); err != nil {
		return geocodedAddress{}, fmt.Errorf("decode geocode response: %w", err)
	}
	if len(results) == 0 {
		return geocodedAddress{}, errAddressNotFound
	}
	latitude, latitudeErr := strconv.ParseFloat(results[0].Lat, 64)
	longitude, longitudeErr := strconv.ParseFloat(results[0].Lon, 64)
	if latitudeErr != nil || longitudeErr != nil {
		return geocodedAddress{}, errors.New("geocode response has invalid coordinates")
	}

	address := geocodedAddress{Point: mapPoint{Latitude: latitude, Longitude: longitude}, DisplayName: results[0].DisplayName}
	g.cache[key] = address
	return address, nil
}

type AddressLookupHandler struct {
	DB       *gorm.DB
	Geocoder AddressGeocoder
}

type addressLookupResponse struct {
	DisplayName string         `json:"displayName"`
	Point       mapPoint       `json:"point"`
	Matches     []addressMatch `json:"matches"`
}

type addressMatch struct {
	ParkingLocationID uint `json:"parkingLocationId"`
	DistanceMeters    int  `json:"distanceMeters"`
}

// Lookup finds the address and the parking sections next to it. No matches means the
// address is not in a paid parking zone.
func (h AddressLookupHandler) Lookup(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(query)) < 3 || len([]rune(query)) > 100 {
		writeError(w, http.StatusBadRequest, "enter an address between 3 and 100 characters")
		return
	}

	address, err := h.Geocoder.GeocodeAddress(query)
	if errors.Is(err, errAddressNotFound) {
		writeError(w, http.StatusNotFound, "address was not found in Novi Sad")
		return
	}
	if err != nil {
		log.Printf("geocode address %q: %v", query, err)
		writeError(w, http.StatusBadGateway, "address search is not available right now")
		return
	}

	var locations []models.ParkingLocation
	err = h.DB.Select("id", "geometry").Where("active = ? AND geometry <> ''", true).Find(&locations).Error
	if err != nil {
		log.Printf("load parking locations for address lookup: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load parking locations")
		return
	}

	matches := []addressMatch{}
	for _, location := range locations {
		distance, err := distanceToGeometryMeters(address.Point, location.Geometry)
		if err != nil {
			log.Printf("parking location %d geometry: %v", location.ID, err)
			continue
		}
		if distance <= addressMatchDistanceMeters {
			matches = append(matches, addressMatch{ParkingLocationID: location.ID, DistanceMeters: int(math.Round(distance))})
		}
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].DistanceMeters < matches[j].DistanceMeters })
	if len(matches) > maxAddressMatches {
		matches = matches[:maxAddressMatches]
	}

	writeJSON(w, http.StatusOK, addressLookupResponse{DisplayName: address.DisplayName, Point: address.Point, Matches: matches})
}

// distanceToGeometryMeters returns the distance from a point to a stored GeoJSON
// MultiLineString or Point.
func distanceToGeometryMeters(target mapPoint, geometryJSON string) (float64, error) {
	var geometry struct {
		Type        string          `json:"type"`
		Coordinates json.RawMessage `json:"coordinates"`
	}
	if err := json.Unmarshal([]byte(geometryJSON), &geometry); err != nil {
		return 0, err
	}

	switch geometry.Type {
	case "Point":
		var coordinate [2]float64
		if err := json.Unmarshal(geometry.Coordinates, &coordinate); err != nil {
			return 0, err
		}
		return distanceMeters(target, mapPoint{Latitude: coordinate[1], Longitude: coordinate[0]}), nil
	case "MultiLineString":
		var lines [][][2]float64
		if err := json.Unmarshal(geometry.Coordinates, &lines); err != nil {
			return 0, err
		}
		closest := math.MaxFloat64
		for _, line := range lines {
			for i := 1; i < len(line); i++ {
				start := mapPoint{Latitude: line[i-1][1], Longitude: line[i-1][0]}
				end := mapPoint{Latitude: line[i][1], Longitude: line[i][0]}
				closest = math.Min(closest, distanceToSegmentMeters(target, start, end))
			}
		}
		return closest, nil
	default:
		return 0, fmt.Errorf("unsupported geometry type %q", geometry.Type)
	}
}

// distanceToSegmentMeters projects the points onto a flat plane around the target, which is
// accurate enough for distances of a few hundred metres.
func distanceToSegmentMeters(target, start, end mapPoint) float64 {
	startX, startY := toLocalMeters(target, start)
	endX, endY := toLocalMeters(target, end)
	segmentX, segmentY := endX-startX, endY-startY
	lengthSquared := segmentX*segmentX + segmentY*segmentY
	if lengthSquared == 0 {
		return math.Hypot(startX, startY)
	}
	// The target is at (0, 0). t is the position of its projection along the segment.
	t := math.Max(0, math.Min(1, -(startX*segmentX+startY*segmentY)/lengthSquared))
	return math.Hypot(startX+t*segmentX, startY+t*segmentY)
}

func distanceMeters(a, b mapPoint) float64 {
	x, y := toLocalMeters(a, b)
	return math.Hypot(x, y)
}

func toLocalMeters(origin, p mapPoint) (float64, float64) {
	const earthRadius = 6371000.0
	latitude := origin.Latitude * math.Pi / 180
	x := (p.Longitude - origin.Longitude) * math.Pi / 180 * math.Cos(latitude) * earthRadius
	y := (p.Latitude - origin.Latitude) * math.Pi / 180 * earthRadius
	return x, y
}
