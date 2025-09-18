package main

import (
    "encoding/json"
    "io/ioutil"
    "log"
    "math"
    "net/http"
    "os"
    "strconv"
)

type Geometry struct {
    Type        string    `json:"type"`
    Coordinates []float64 `json:"coordinates"` // [lon, lat]
}

type Properties struct {
    LaaCountry       string `json:"LAA_COUNTRY"`
    LaaCountryName   string `json:"LAA_COUNTRY_NAME"`
    LaaAdminArea1    string `json:"LAA_ADMIN_AREA_1"`
    LaaAdminArea1Name string `json:"LAA_ADMIN_AREA_1_NAME"`
    LaaAdminArea2    string `json:"LAA_ADMIN_AREA_2"`
    LaaAdminArea2Name string `json:"LAA_ADMIN_AREA_2_NAME"`
    LaaMetro         string `json:"LAA_METRO"`
    LaaMetroName     string `json:"LAA_METRO_NAME"`
}

type Feature struct {
    Type       string     `json:"type"`
    Geometry   Geometry   `json:"geometry"`
    Properties Properties `json:"properties"`
}

type FeatureCollection struct {
    Type     string    `json:"type"`
    Features []Feature `json:"features"`
}

type RequestPayload struct {
    Lat float64 `json:"lat"`
    Lon float64 `json:"lon"`
}

type ResponsePayload struct {
    LaaCountry        string `json:"laa_country"`
    LaaCountryName    string `json:"laa_country_name"`
    LaaAdminArea1     string `json:"laa_admin_area_1"`
    LaaAdminArea1Name string `json:"laa_admin_area_1_name"`
    LaaAdminArea2     string `json:"laa_admin_area_2"`
    LaaAdminArea2Name string `json:"laa_admin_area_2_name"`
    LaaMetro          string `json:"laa_metro"`
    LaaMetroName      string `json:"laa_metro_name"`
}

var features []Feature
var debugMode bool
var neighborCandidates int = 200 // optional for logging only

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
    const R = 6371.0 // Earth radius in km
    dLat := (lat2 - lat1) * math.Pi / 180
    dLon := (lon2 - lon1) * math.Pi / 180
    a := math.Sin(dLat/2)*math.Sin(dLat/2) +
        math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
            math.Sin(dLon/2)*math.Sin(dLon/2)
    c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
    return R * c
}

func findClosest(lat, lon float64) *Feature {
    bestDist := math.MaxFloat64
    var bestFeature *Feature
    count := 0
    for i := range features {
        fLat := features[i].Geometry.Coordinates[1]
        fLon := features[i].Geometry.Coordinates[0]
        dist := haversine(lat, lon, fLat, fLon)
        count++
        if debugMode && count <= neighborCandidates {
            log.Printf("  candidate[%d]: lon=%.6f lat=%.6f dist_km=%.4f country=%s admin1=%s admin2=%s",
                count-1, fLon, fLat, dist,
                features[i].Properties.LaaCountry,
                features[i].Properties.LaaAdminArea1,
                features[i].Properties.LaaAdminArea2)
        }
        if dist < bestDist {
            bestDist = dist
            bestFeature = &features[i]
        }
    }
    if debugMode {
        log.Printf("  chosen: lon=%.6f lat=%.6f dist_km=%.4f props=%+v",
            bestFeature.Geometry.Coordinates[0],
            bestFeature.Geometry.Coordinates[1],
            bestDist,
            bestFeature.Properties)
    }
    return bestFeature
}

func closestHandler(w http.ResponseWriter, r *http.Request) {
    var payload RequestPayload
    err := json.NewDecoder(r.Body).Decode(&payload)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    if debugMode {
        log.Printf("Query (lat=%.6f lon=%.6f)", payload.Lat, payload.Lon)
    }

    closest := findClosest(payload.Lat, payload.Lon)
    if closest == nil {
        http.Error(w, "No features loaded", http.StatusInternalServerError)
        return
    }

    resp := ResponsePayload{
        LaaCountry:        closest.Properties.LaaCountry,
        LaaCountryName:    closest.Properties.LaaCountryName,
        LaaAdminArea1:     closest.Properties.LaaAdminArea1,
        LaaAdminArea1Name: closest.Properties.LaaAdminArea1Name,
        LaaAdminArea2:     closest.Properties.LaaAdminArea2,
        LaaAdminArea2Name: closest.Properties.LaaAdminArea2Name,
        LaaMetro:          closest.Properties.LaaMetro,
        LaaMetroName:      closest.Properties.LaaMetroName,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

func main() {
    // debug mode
    if os.Getenv("GEOAPI_DEBUG") == "1" || os.Getenv("GEOAPI_DEBUG") == "true" {
        debugMode = true
    }

    if n := os.Getenv("NEIGHBOR_CANDIDATES"); n != "" {
        if val, err := strconv.Atoi(n); err == nil {
            neighborCandidates = val
        }
    }

    // load geo.json
    data, err := ioutil.ReadFile("geo.json")
    if err != nil {
        log.Fatal("Failed to read geo.json:", err)
    }

    var fc FeatureCollection
    if err := json.Unmarshal(data, &fc); err != nil {
        log.Fatal("Failed to parse geo.json:", err)
    }

    features = fc.Features
    log.Printf("Loaded %d features from geo.json", len(features))
    log.Printf("Listening on :8080 (neighborCandidates=%d debug=%v)", neighborCandidates, debugMode)

    http.HandleFunc("/closest", closestHandler)
    log.Fatal(http.ListenAndServe(":8080", nil))
}
