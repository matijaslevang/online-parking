// Command import-zones builds the parking section catalogue from the street lists of
// JKP "Parking servis" Novi Sad (parkingns.rs) and street geometry from OpenStreetMap.
//
// Run it from services/parking when the official zone lists change:
//
//	go run ./cmd/import-zones
//
// The result is committed and embedded into the service, so the service itself never
// calls these external sites.
package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const outputPath = "internal/database/data/parking_sections.geojson"

const userAgent = "online-parking-zone-import/1.0"

var zonePages = []struct {
	zone string
	url  string
}{
	{zone: "EXTRA", url: "https://parkingns.rs/parkiralista/ekstra-zona/"},
	{zone: "RED", url: "https://parkingns.rs/parkiralista/crvena-zona/"},
	{zone: "BLUE", url: "https://parkingns.rs/parkiralista/plava-zona/"},
	{zone: "WHITE", url: "https://parkingns.rs/parkiralista/bela-zona/"},
}

// Novi Sad and Petrovaradin. Every named street and square inside is downloaded in one request.
const overpassQuery = `[out:json][timeout:120];
(
  way["highway"]["name"](45.225,19.77,45.30,19.90);
  way["place"="square"]["name"](45.225,19.77,45.30,19.90);
);
out geom;`

var cityCenter = point{lat: 45.2551, lon: 19.8452}

// Cross streets are searched this far from the parking street. Some of them end before the
// parking street in OpenStreetMap, so the limit is generous.
const maxCrossingDistanceMeters = 300.0

// Street nodes this much farther than the closest one still count as the crossing. Boulevards have
// two carriageways, and only one of them may connect to the rest of the street.
const crossingToleranceMeters = 25.0

var (
	entryPattern    = regexp.MustCompile(`zone-title h5-sm">([^<]+)</li>`)
	lotCodesPattern = regexp.MustCompile(`\s*\(([\d,\s]+)\)\s*$`)
	rangePattern    = regexp.MustCompile(`^[оo]д (.+?) до (.+)$`)
	romanPattern    = regexp.MustCompile(`\s+[IVX]+(-[IVX]+)?$`)
)

// Plateaus and markets that are not streets in OpenStreetMap. Coordinates are taken from the
// OpenStreetMap objects with these names (station, stadium, market, the crossing of two streets).
var landmarkPoints = map[string]point{
	"Железничка станица":                      {lat: 45.264734, lon: 19.829498},
	"Плато Вујадина Бошкова":                  {lat: 45.248033, lon: 19.843270},
	"Плато уз стадион „Карађорђе”":            {lat: 45.246877, lon: 19.842212},
	"Темеринска пијаца":                       {lat: 45.262410, lon: 19.842778},
	"Угао Новосадског сајма и Хајдук Вељкове": {lat: 45.254085, lon: 19.824274},
}

type point struct {
	lat float64
	lon float64
}

type osmWay struct {
	ID       int64             `json:"id"`
	Nodes    []int64           `json:"nodes"`
	Geometry []osmPoint        `json:"geometry"`
	Tags     map[string]string `json:"tags"`
}

type osmPoint struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type zoneEntry struct {
	zone       string
	sourceText string
	street     string
	detail     string
	rangeFrom  string
	rangeTo    string
	lotCodes   []string
}

type feature struct {
	Type       string            `json:"type"`
	Properties featureProperties `json:"properties"`
	Geometry   *featureGeometry  `json:"geometry"`
}

type featureProperties struct {
	Name        string   `json:"name"`
	Zone        string   `json:"zone"`
	Street      string   `json:"street"`
	From        string   `json:"from"`
	To          string   `json:"to"`
	Detail      string   `json:"detail"`
	LotCodes    []string `json:"lotCodes"`
	Approximate bool     `json:"approximate"`
	SourceText  string   `json:"sourceText"`
}

// Coordinates are [][][2]float64 for a MultiLineString and [2]float64 for a Point.
type featureGeometry struct {
	Type        string `json:"type"`
	Coordinates any    `json:"coordinates"`
}

type featureCollection struct {
	Type     string    `json:"type"`
	Source   string    `json:"source"`
	Imported string    `json:"imported"`
	Features []feature `json:"features"`
}

func main() {
	log.SetFlags(0)

	var entries []zoneEntry
	for _, page := range zonePages {
		pageEntries, err := fetchZoneEntries(page.zone, page.url)
		if err != nil {
			log.Fatalf("read %s zone list: %v", page.zone, err)
		}
		log.Printf("%s zone: %d entries", page.zone, len(pageEntries))
		entries = append(entries, pageEntries...)
	}

	// The public Overpass server is often busy, so a failed download is retried.
	var ways []osmWay
	var err error
	for attempt := 1; attempt <= 3; attempt++ {
		ways, err = fetchOSMWays()
		if err == nil {
			break
		}
		log.Printf("OpenStreetMap download failed (attempt %d): %v", attempt, err)
		time.Sleep(10 * time.Second)
	}
	if err != nil {
		log.Fatalf("download OpenStreetMap streets: %v", err)
	}
	log.Printf("OpenStreetMap: %d named ways", len(ways))

	waysByName := map[string][]osmWay{}
	for _, way := range ways {
		waysByName[way.Tags["name"]] = append(waysByName[way.Tags["name"]], way)
	}

	collection := featureCollection{
		Type:     "FeatureCollection",
		Source:   "Street lists: JKP Parking servis Novi Sad (parkingns.rs). Geometry: © OpenStreetMap contributors (ODbL).",
		Imported: time.Now().Format("2006-01-02"),
	}
	usedNames := map[string]bool{}
	for _, entry := range entries {
		result := buildFeature(entry, ways, waysByName)
		if usedNames[result.Properties.Name] {
			result.Properties.Name += " (" + strings.Join(entry.lotCodes, ", ") + ")"
		}
		usedNames[result.Properties.Name] = true
		if result.Geometry == nil {
			log.Printf("NO GEOMETRY  %s", entry.sourceText)
		} else if result.Properties.Approximate {
			log.Printf("APPROXIMATE  %s", entry.sourceText)
		}
		collection.Features = append(collection.Features, result)
	}

	output, err := json.MarshalIndent(collection, "", " ")
	if err != nil {
		log.Fatalf("encode result: %v", err)
	}
	if err := os.WriteFile(outputPath, output, 0o644); err != nil {
		log.Fatalf("write %s: %v", outputPath, err)
	}
	log.Printf("wrote %d sections to %s", len(collection.Features), outputPath)
}

func fetchZoneEntries(zone, pageURL string) ([]zoneEntry, error) {
	body, err := httpGet(pageURL)
	if err != nil {
		return nil, err
	}
	var entries []zoneEntry
	for _, match := range entryPattern.FindAllStringSubmatch(string(body), -1) {
		entries = append(entries, parseEntry(zone, html.UnescapeString(strings.TrimSpace(match[1]))))
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no streets found on %s, the page layout may have changed", pageURL)
	}
	return entries, nil
}

// parseEntry splits a line such as
// "Игњата Павласа (од Дунавске улице до Улице Константина Данила) (781)".
func parseEntry(zone, text string) zoneEntry {
	entry := zoneEntry{zone: zone, sourceText: text}

	// A few entries are typed with Latin letters that look like Cyrillic ones.
	rest := strings.NewReplacer("J", "Ј", "oд ", "од ").Replace(text)
	if match := lotCodesPattern.FindStringSubmatch(rest); match != nil {
		for _, code := range strings.Split(match[1], ",") {
			entry.lotCodes = append(entry.lotCodes, strings.TrimSpace(code))
		}
		rest = strings.TrimSpace(strings.TrimSuffix(rest, match[0]))
	}

	switch {
	case strings.HasSuffix(rest, ")") && strings.Contains(rest, " ("):
		openIndex := strings.Index(rest, " (")
		entry.street = rest[:openIndex]
		entry.detail = strings.TrimSuffix(rest[openIndex+2:], ")")
	case strings.Contains(rest, " – "):
		parts := strings.SplitN(rest, " – ", 2)
		entry.street, entry.detail = parts[0], parts[1]
	default:
		entry.street = rest
	}

	if streetName, place, found := strings.Cut(entry.street, " – "); found {
		entry.street = streetName
		entry.detail = strings.TrimSpace(place + " " + entry.detail)
	}
	if streetName, place, found := strings.Cut(entry.street, ", "); found {
		entry.street = streetName
		entry.detail = strings.TrimSpace(place + " " + entry.detail)
	}
	// "СПЕНС I (Сутјеска улица, од ...)" names the street only inside the brackets.
	if streetName, detail, found := strings.Cut(entry.detail, " улица, "); found {
		entry.street = streetName
		entry.detail = detail
	}
	entry.street = strings.TrimSpace(romanPattern.ReplaceAllString(entry.street, ""))
	entry.street = strings.TrimSuffix(entry.street, " улица")

	if match := rangePattern.FindStringSubmatch(entry.detail); match != nil {
		entry.rangeFrom, entry.rangeTo = match[1], match[2]
	}
	return entry
}

func fetchOSMWays() ([]osmWay, error) {
	form := url.Values{"data": {overpassQuery}}
	request, err := http.NewRequest(http.MethodPost, "https://overpass-api.de/api/interpreter", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("User-Agent", userAgent)
	response, err := (&http.Client{Timeout: 3 * time.Minute}).Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("overpass returned %s", response.Status)
	}
	var result struct {
		Elements []osmWay `json:"elements"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Elements, nil
}

func httpGet(pageURL string) ([]byte, error) {
	request, err := http.NewRequest(http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)
	response, err := (&http.Client{Timeout: 30 * time.Second}).Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned %s", pageURL, response.Status)
	}
	return io.ReadAll(response.Body)
}

func buildFeature(entry zoneEntry, allWays []osmWay, waysByName map[string][]osmWay) feature {
	result := feature{
		Type: "Feature",
		Properties: featureProperties{
			Name:       toLatin(strings.TrimSpace(lotCodesPattern.ReplaceAllString(entry.sourceText, ""))),
			Zone:       entry.zone,
			Street:     toLatin(entry.street),
			Detail:     toLatin(entry.detail),
			LotCodes:   entry.lotCodes,
			SourceText: entry.sourceText,
		},
	}

	if landmark, found := landmarkPoints[entry.street]; found {
		result.Geometry = &featureGeometry{Type: "Point", Coordinates: toCoordinates([]point{landmark})[0]}
		return result
	}

	streetName, found := findStreetName(entry.street, waysByName)
	if !found {
		result.Properties.Approximate = true
		return result
	}
	streetWays := waysByName[streetName]
	result.Properties.Street = latinName(streetWays[0])

	if entry.rangeFrom != "" {
		path, fromName, toName, cut := cutStreetBetween(streetWays, allWays, entry.rangeFrom, entry.rangeTo)
		result.Properties.From = fromName
		result.Properties.To = toName
		if cut {
			result.Geometry = &featureGeometry{Type: "MultiLineString", Coordinates: [][][2]float64{toCoordinates(path)}}
			return result
		}
	}

	result.Geometry = &featureGeometry{Type: "MultiLineString", Coordinates: componentNearCenter(streetWays)}
	// Courtyards and house-number ranges are only part of the street, so the whole street is an approximation.
	partialDetail := strings.Contains(entry.detail, "к. бр.") || strings.Contains(entry.detail, "код ") ||
		strings.Contains(entry.detail, "двориште") || strings.Contains(entry.detail, "иза ")
	result.Properties.Approximate = entry.rangeFrom != "" || partialDetail
	return result
}

// findStreetName returns the OpenStreetMap name of a listed street. Official lists and OSM
// sometimes differ ("Булевар краља Петра Првог" and "Булевар краља Петра I"), so a close
// match is accepted when there is no exact one.
func findStreetName(street string, waysByName map[string][]osmWay) (string, bool) {
	if _, found := waysByName[street]; found {
		return street, true
	}
	bestName, bestScore := "", 0.0
	for name := range waysByName {
		if score := nameSimilarity(street, name); score > bestScore {
			bestName, bestScore = name, score
		}
	}
	if bestScore >= 0.75 {
		return bestName, true
	}

	// The official list sometimes shortens the name: "Илије Огњановића" is "Илије Огњановића Абуказема".
	shortestName := ""
	for name := range waysByName {
		if containsAllWords(name, street) && (shortestName == "" || len(name) < len(shortestName)) {
			shortestName = name
		}
	}
	return shortestName, shortestName != ""
}

func containsAllWords(name, words string) bool {
	nameWordList := nameWords(name)
	for _, word := range nameWords(words) {
		found := false
		for _, nameWord := range nameWordList {
			if wordsMatch(word, nameWord) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// cutStreetBetween returns the part of the street between the two cross streets as a list of points.
func cutStreetBetween(streetWays, allWays []osmWay, fromText, toText string) ([]point, string, string, bool) {
	nodePoints, neighbours := buildGraph(streetWays)
	crossingWays := waysCrossing(nodePoints, allWays, streetWays[0].Tags["name"])

	fromNodes, fromName, fromFound := findCrossing(fromText, crossingWays, nodePoints)
	toNodes, toName, toFound := findCrossing(toText, crossingWays, nodePoints)
	if !fromFound {
		fromName = toLatin(fromText)
	}
	if !toFound {
		toName = toLatin(toText)
	}
	if !fromFound || !toFound {
		return nil, fromName, toName, false
	}

	// On short streets a node can be close to both cross streets. It cannot be both ends.
	isToNode := map[int64]bool{}
	for _, nodeID := range toNodes {
		isToNode[nodeID] = true
	}
	var onlyFromNodes []int64
	for _, nodeID := range fromNodes {
		if isToNode[nodeID] {
			delete(isToNode, nodeID)
		} else {
			onlyFromNodes = append(onlyFromNodes, nodeID)
		}
	}
	var onlyToNodes []int64
	for nodeID := range isToNode {
		onlyToNodes = append(onlyToNodes, nodeID)
	}
	if len(onlyFromNodes) == 0 || len(onlyToNodes) == 0 {
		return nil, fromName, toName, false
	}
	fromNodes, toNodes = onlyFromNodes, onlyToNodes

	path, found := shortestPath(fromNodes, toNodes, nodePoints, neighbours)
	return path, fromName, toName, found && len(path) >= 2
}

func buildGraph(ways []osmWay) (map[int64]point, map[int64][]int64) {
	nodePoints := map[int64]point{}
	neighbours := map[int64][]int64{}
	for _, way := range ways {
		for i, nodeID := range way.Nodes {
			nodePoints[nodeID] = point{lat: way.Geometry[i].Lat, lon: way.Geometry[i].Lon}
			if i > 0 {
				previous := way.Nodes[i-1]
				neighbours[nodeID] = append(neighbours[nodeID], previous)
				neighbours[previous] = append(neighbours[previous], nodeID)
			}
		}
	}
	return nodePoints, neighbours
}

func waysCrossing(streetNodes map[int64]point, allWays []osmWay, streetName string) []osmWay {
	var crossing []osmWay
	for _, way := range allWays {
		if way.Tags["name"] == streetName {
			continue
		}
		for _, wayPoint := range way.Geometry {
			if closestNodeDistance(point{lat: wayPoint.Lat, lon: wayPoint.Lon}, streetNodes) <= maxCrossingDistanceMeters {
				crossing = append(crossing, way)
				break
			}
		}
	}
	return crossing
}

// findCrossing picks the cross street whose name best matches the text from the official list
// and returns the street nodes where it meets the parking street.
func findCrossing(text string, crossingWays []osmWay, streetNodes map[int64]point) ([]int64, string, bool) {
	cleaned := text
	for _, separator := range []string{" и ", " к. бр.", " код ", ","} {
		cleaned, _, _ = strings.Cut(cleaned, separator)
	}

	bestScore := 0.0
	var bestWays []osmWay
	for _, way := range crossingWays {
		score := nameSimilarity(cleaned, way.Tags["name"])
		if score > bestScore {
			bestScore, bestWays = score, []osmWay{way}
		} else if score == bestScore && score > 0 {
			bestWays = append(bestWays, way)
		}
	}
	if bestScore < 0.5 {
		return nil, "", false
	}

	distanceToCrossStreet := map[int64]float64{}
	closestDistance := math.MaxFloat64
	for nodeID, nodePoint := range streetNodes {
		distanceToCrossStreet[nodeID] = math.MaxFloat64
		for _, way := range bestWays {
			for _, wayPoint := range way.Geometry {
				distance := distanceMeters(nodePoint, point{lat: wayPoint.Lat, lon: wayPoint.Lon})
				distanceToCrossStreet[nodeID] = min(distanceToCrossStreet[nodeID], distance)
			}
		}
		closestDistance = min(closestDistance, distanceToCrossStreet[nodeID])
	}

	var crossingNodes []int64
	for nodeID, distance := range distanceToCrossStreet {
		if distance <= closestDistance+crossingToleranceMeters {
			crossingNodes = append(crossingNodes, nodeID)
		}
	}
	return crossingNodes, latinName(bestWays[0]), closestDistance <= maxCrossingDistanceMeters
}

func closestNodeDistance(target point, nodes map[int64]point) float64 {
	closest := math.MaxFloat64
	for _, nodePoint := range nodes {
		closest = min(closest, distanceMeters(target, nodePoint))
	}
	return closest
}

// shortestPath is Dijkstra's algorithm over the street's nodes, from any of the start nodes to
// the closest of the end nodes. Streets have at most a few hundred nodes, so a simple scan for
// the closest unvisited node is fast enough.
func shortestPath(fromNodes, toNodes []int64, nodePoints map[int64]point, neighbours map[int64][]int64) ([]point, bool) {
	distances := map[int64]float64{}
	for _, nodeID := range fromNodes {
		distances[nodeID] = 0
	}
	isTarget := map[int64]bool{}
	for _, nodeID := range toNodes {
		isTarget[nodeID] = true
	}
	previous := map[int64]int64{}
	visited := map[int64]bool{}

	var end int64
	for {
		current, currentDistance, found := int64(0), math.MaxFloat64, false
		for nodeID, distance := range distances {
			if !visited[nodeID] && distance < currentDistance {
				current, currentDistance, found = nodeID, distance, true
			}
		}
		if !found {
			return nil, false
		}
		if isTarget[current] {
			end = current
			break
		}
		visited[current] = true
		for _, next := range neighbours[current] {
			distance := currentDistance + distanceMeters(nodePoints[current], nodePoints[next])
			if known, seen := distances[next]; !seen || distance < known {
				distances[next] = distance
				previous[next] = current
			}
		}
	}

	path := []point{nodePoints[end]}
	for nodeID := end; ; {
		previousID, found := previous[nodeID]
		if !found {
			break
		}
		nodeID = previousID
		path = append([]point{nodePoints[nodeID]}, path...)
	}
	return path, true
}

// componentNearCenter returns the connected part of a street closest to the city centre.
// Some street names exist in more than one part of the city.
func componentNearCenter(ways []osmWay) [][][2]float64 {
	componentOf := map[int]int{}
	for i := range ways {
		componentOf[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for componentOf[i] != i {
			i = componentOf[i]
		}
		return i
	}
	for i := range ways {
		for j := i + 1; j < len(ways); j++ {
			if sharesNode(ways[i], ways[j]) {
				componentOf[find(j)] = find(i)
			}
		}
	}

	bestComponent, bestDistance := 0, math.MaxFloat64
	for i, way := range ways {
		for _, wayPoint := range way.Geometry {
			if distance := distanceMeters(cityCenter, point{lat: wayPoint.Lat, lon: wayPoint.Lon}); distance < bestDistance {
				bestComponent, bestDistance = find(i), distance
			}
		}
	}

	var lines [][][2]float64
	for i, way := range ways {
		if find(i) != bestComponent {
			continue
		}
		var line []point
		for _, wayPoint := range way.Geometry {
			line = append(line, point{lat: wayPoint.Lat, lon: wayPoint.Lon})
		}
		lines = append(lines, toCoordinates(line))
	}
	return lines
}

func sharesNode(first, second osmWay) bool {
	for _, firstNode := range first.Nodes {
		for _, secondNode := range second.Nodes {
			if firstNode == secondNode {
				return true
			}
		}
	}
	return false
}

// toCoordinates converts points to GeoJSON [longitude, latitude] pairs rounded to about 10 cm.
func toCoordinates(points []point) [][2]float64 {
	coordinates := make([][2]float64, 0, len(points))
	for _, p := range points {
		coordinates = append(coordinates, [2]float64{math.Round(p.lon*1e6) / 1e6, math.Round(p.lat*1e6) / 1e6})
	}
	return coordinates
}

func distanceMeters(a, b point) float64 {
	const earthRadius = 6371000.0
	latitude := (a.lat + b.lat) / 2 * math.Pi / 180
	x := (b.lon - a.lon) * math.Pi / 180 * math.Cos(latitude)
	y := (b.lat - a.lat) * math.Pi / 180
	return math.Sqrt(x*x+y*y) * earthRadius
}

// nameSimilarity compares street names written in different grammatical cases, for example
// "Дунавске улице" and "Дунавска". It is the share of words that match.
func nameSimilarity(first, second string) float64 {
	firstWords := nameWords(first)
	secondWords := nameWords(second)
	if len(firstWords) == 0 || len(secondWords) == 0 {
		return 0
	}
	matched := 0
	for _, firstWord := range firstWords {
		for _, secondWord := range secondWords {
			if wordsMatch(firstWord, secondWord) {
				matched++
				break
			}
		}
	}
	return float64(matched) / float64(max(len(firstWords), len(secondWords)))
}

func nameWords(name string) []string {
	replacer := strings.NewReplacer(".", " ", ",", " ", "„", " ", "”", " ", "\"", " ", "-", " ", "–", " ")
	var words []string
	for _, word := range strings.Fields(strings.ToLower(replacer.Replace(name))) {
		if word == "улица" || word == "улице" || word == "улицу" || len([]rune(word)) < 2 {
			continue
		}
		words = append(words, word)
	}
	return words
}

// wordsMatch accepts the same word with a different ending, such as "Дунавске" and "Дунавска".
func wordsMatch(first, second string) bool {
	if first == second {
		return true
	}
	firstRunes, secondRunes := []rune(first), []rune(second)
	common := 0
	for common < len(firstRunes) && common < len(secondRunes) && firstRunes[common] == secondRunes[common] {
		common++
	}
	return common >= 3 && common >= max(len(firstRunes), len(secondRunes))-3
}

func latinName(way osmWay) string {
	if latin := way.Tags["name:sr-Latn"]; latin != "" {
		return latin
	}
	return toLatin(way.Tags["name"])
}

var cyrillicToLatin = map[rune]string{
	'А': "A", 'Б': "B", 'В': "V", 'Г': "G", 'Д': "D", 'Ђ': "Đ", 'Е': "E", 'Ж': "Ž", 'З': "Z", 'И': "I",
	'Ј': "J", 'К': "K", 'Л': "L", 'Љ': "Lj", 'М': "M", 'Н': "N", 'Њ': "Nj", 'О': "O", 'П': "P", 'Р': "R",
	'С': "S", 'Т': "T", 'Ћ': "Ć", 'У': "U", 'Ф': "F", 'Х': "H", 'Ц': "C", 'Ч': "Č", 'Џ': "Dž", 'Ш': "Š",
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'ђ': "đ", 'е': "e", 'ж': "ž", 'з': "z", 'и': "i",
	'ј': "j", 'к': "k", 'л': "l", 'љ': "lj", 'м': "m", 'н': "n", 'њ': "nj", 'о': "o", 'п': "p", 'р': "r",
	'с': "s", 'т': "t", 'ћ': "ć", 'у': "u", 'ф': "f", 'х': "h", 'ц': "c", 'ч': "č", 'џ': "dž", 'ш': "š",
}

func toLatin(text string) string {
	var builder strings.Builder
	for _, character := range text {
		if latin, found := cyrillicToLatin[character]; found {
			builder.WriteString(latin)
		} else {
			builder.WriteRune(character)
		}
	}
	return builder.String()
}
