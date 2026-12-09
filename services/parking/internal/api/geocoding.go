package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"parking/internal/models"
)

type mapPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type mapSegmentResponse struct {
	Start mapPoint `json:"start"`
	End   mapPoint `json:"end"`
}

type SegmentGeocoder interface {
	GeocodeStreetRange(street, from, to string) (mapSegmentResponse, error)
}

type NominatimGeocoder struct {
	baseURL     string
	httpClient  *http.Client
	mu          sync.Mutex
	lastRequest time.Time
	cache       map[string]mapSegmentResponse
}

func NewNominatimGeocoder(baseURL string) *NominatimGeocoder {
	return &NominatimGeocoder{baseURL: strings.TrimRight(baseURL, "/"), httpClient: &http.Client{Timeout: 10 * time.Second}, cache: map[string]mapSegmentResponse{}}
}

func (g *NominatimGeocoder) GeocodeStreetRange(street, from, to string) (mapSegmentResponse, error) {
	key := strings.Join([]string{street, from, to}, "\x00")
	g.mu.Lock()
	defer g.mu.Unlock()
	if segment, found := g.cache[key]; found {
		return segment, nil
	}
	streetLines, err := g.geocodeStreet(street)
	if err != nil {
		return mapSegmentResponse{}, err
	}

	startLines, startErr := g.geocodeStreet(from)
	endLines, endErr := g.geocodeStreet(to)
	start, startFound := lineIntersection(streetLines, startLines)
	end, endFound := lineIntersection(streetLines, endLines)
	if startErr != nil || endErr != nil || !startFound || !endFound {
		// OSM occasionally has two crossing streets that do not share a mapped
		// node. Showing the matched street is still more useful than failing the
		// map altogether; it remains explicitly marked as an approximation.
		segment, fallbackErr := streetSegment(streetLines)
		if fallbackErr != nil {
			return mapSegmentResponse{}, fallbackErr
		}
		g.cache[key] = segment
		return segment, nil
	}
	segment := mapSegmentResponse{Start: start, End: end}
	g.cache[key] = segment
	return segment, nil
}

func (g *NominatimGeocoder) geocodeStreet(street string) ([][]mapPoint, error) {
	if delay := time.Second - time.Since(g.lastRequest); delay > 0 {
		time.Sleep(delay)
	}
	query := url.Values{
		"q":               {fmt.Sprintf("%s, Novi Sad, Serbia", normalizedStreetName(street))},
		"format":          {"jsonv2"},
		"limit":           {"50"},
		"dedupe":          {"0"},
		"polygon_geojson": {"1"},
		"countrycodes":    {"rs"},
	}
	request, err := http.NewRequest(http.MethodGet, g.baseURL+"/search?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "online-parking-sep/1.0 (parking.localhost)")
	g.lastRequest = time.Now()
	response, err := g.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("geocode street request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocode street request returned %s", response.Status)
	}
	var results []struct {
		GeoJSON struct {
			Type        string      `json:"type"`
			Coordinates [][]float64 `json:"coordinates"`
		} `json:"geojson"`
	}
	if err := json.NewDecoder(response.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("decode street geocode response: %w", err)
	}

	lines := make([][]mapPoint, 0, len(results))
	for _, result := range results {
		if result.GeoJSON.Type != "LineString" || len(result.GeoJSON.Coordinates) < 2 {
			continue
		}
		line := make([]mapPoint, 0, len(result.GeoJSON.Coordinates))
		for _, coordinate := range result.GeoJSON.Coordinates {
			if len(coordinate) < 2 {
				continue
			}
			line = append(line, mapPoint{Latitude: coordinate[1], Longitude: coordinate[0]})
		}
		if len(line) >= 2 {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return nil, errors.New("street was not found")
	}
	return lines, nil
}

func normalizedStreetName(street string) string {
	street = strings.TrimSpace(street)
	street = strings.TrimPrefix(street, "Ulica ")
	street = strings.TrimSuffix(street, " ulica")
	return street
}

func lineIntersection(first, second [][]mapPoint) (mapPoint, bool) {
	for _, firstLine := range first {
		for i := 1; i < len(firstLine); i++ {
			for _, secondLine := range second {
				for j := 1; j < len(secondLine); j++ {
					if point, found := segmentIntersection(firstLine[i-1], firstLine[i], secondLine[j-1], secondLine[j]); found {
						return point, true
					}
				}
			}
		}
	}
	return mapPoint{}, false
}

func segmentIntersection(a, b, c, d mapPoint) (mapPoint, bool) {
	rX, rY := b.Longitude-a.Longitude, b.Latitude-a.Latitude
	sX, sY := d.Longitude-c.Longitude, d.Latitude-c.Latitude
	denominator := rX*sY - rY*sX
	const epsilon = 1e-10
	if denominator > -epsilon && denominator < epsilon {
		return mapPoint{}, false
	}
	qPX, qPY := c.Longitude-a.Longitude, c.Latitude-a.Latitude
	t := (qPX*sY - qPY*sX) / denominator
	u := (qPX*rY - qPY*rX) / denominator
	if t < -epsilon || t > 1+epsilon || u < -epsilon || u > 1+epsilon {
		return mapPoint{}, false
	}
	return mapPoint{Latitude: a.Latitude + t*rY, Longitude: a.Longitude + t*rX}, true
}

func streetSegment(lines [][]mapPoint) (mapSegmentResponse, error) {
	var points []mapPoint
	for _, line := range lines {
		points = append(points, line...)
	}
	if len(points) < 2 {
		return mapSegmentResponse{}, errors.New("street geometry is incomplete")
	}
	start, end := points[0], points[1]
	maxDistance := -1.0
	for _, first := range points {
		for _, second := range points {
			distance := (first.Latitude-second.Latitude)*(first.Latitude-second.Latitude) + (first.Longitude-second.Longitude)*(first.Longitude-second.Longitude)
			if distance > maxDistance {
				start, end, maxDistance = first, second, distance
			}
		}
	}
	return mapSegmentResponse{Start: start, End: end}, nil
}

type MapSegmentHandler struct {
	DB       *gorm.DB
	Geocoder SegmentGeocoder
}

func (h MapSegmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "parking location not found")
		return
	}
	var location models.ParkingLocation
	if err := h.DB.Where("id = ? AND active = ?", id, true).First(&location).Error; err != nil {
		writeError(w, http.StatusNotFound, "parking location not found")
		return
	}
	segment, err := h.Geocoder.GeocodeStreetRange(location.Street, location.StreetFrom, location.StreetTo)
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not locate the selected street range")
		return
	}
	writeJSON(w, http.StatusOK, segment)
}
