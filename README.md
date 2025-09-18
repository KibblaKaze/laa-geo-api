# GeoAPI (Go)

This project is a simple RESTful API written in Go that provides geographical area attributes for the nearest point based on latitude and longitude.  
It exposes a single endpoint:

- `POST /closest` – Returns the geographical attributes (country, admin areas, metro) of the nearest point to the provided latitude and longitude.

The dataset is loaded from `geo.json`.

---

## Requirements

- Go 1.18+ (or any recent Go version)  
- `geo.json` file in the project root directory  
  (This file should be a GeoJSON `FeatureCollection` with `Point` geometries and `properties` like `LAA_COUNTRY`, `LAA_ADMIN_AREA_1`, etc.)

---

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/KibblaKaze/laa-geo-api.git
cd laa-geo-api
```

### 2. Confirm the dataset file

Ensure the `geo.json` file is in the same directory as `main.go`.  
The loader in `main.go` expects a **GeoJSON FeatureCollection**, e.g.:

```json
{
  "type": "FeatureCollection",
  "features": [
    {
      "type": "Feature",
      "geometry": { "type": "Point", "coordinates": [-117.0198887, 46.7776659] },
      "properties": {
        "LAA_COUNTRY": "US",
        "LAA_COUNTRY_NAME": "United States",
        "LAA_ADMIN_AREA_1": "US16",
        "LAA_ADMIN_AREA_1_NAME": "Idaho",
        "LAA_METRO": "0",
        "LAA_METRO_NAME": "Non Metropolitan Area",
        "LAA_ADMIN_AREA_2": "US16057",
        "LAA_ADMIN_AREA_2_NAME": "Latah"
      }
    }
  ]
}
```

### 3. Run the API locally

```bash
go run main.go
```

You should see:

```
Loaded 706282 features from geo.json
Listening on :8080 (neighborCandidates=200 debug=false)
```

---

## Environment Variables

- `GEOAPI_DEBUG` – Set to `1` or `true` to enable debug logging.  
- `NEIGHBOR_CANDIDATES` – Optional, number of neighbor candidates to log when debug is enabled. Default is `200`.

Example (PowerShell):

```powershell
$env:GEOAPI_DEBUG = "1"
$env:NEIGHBOR_CANDIDATES = "200"
go run main.go
```

---

## Endpoint

### `POST /closest`

Returns the closest geographical point and its attributes.

- **Content-Type:** `application/json`  
- **Request Body:**

```json
{
  "lat": 46.73,
  "lon": -117
}
```

- **Response Body:**

```json
{
  "laa_country": "US",
  "laa_country_name": "United States",
  "laa_admin_area_1": "US16",
  "laa_admin_area_1_name": "Idaho",
  "laa_admin_area_2": "US16057",
  "laa_admin_area_2_name": "Latah",
  "laa_metro": "0",
  "laa_metro_name": "Non Metropolitan Area"
}
```

---

### Example `curl` Request

```bash
curl -X POST http://localhost:8080/closest \
     -H "Content-Type: application/json" \
     -d '{"lat":46.73,"lon":-117}'
```

- If debug mode is enabled, logs show the candidate points examined and the chosen nearest point:

```
Query (lat=46.732216 lon=-117.000229)
  candidate[0]: lon=-116.555989 lat=46.799341 dist_km=42.123 country=US admin1=US16 admin2=US16057
  chosen: lon=-116.555989 lat=46.799341 dist_km=42.123 props={...}
```

---

## Project Structure

```
main.go       # Main Go source file
geo.json      # GeoJSON dataset of points
README.md     # Project documentation
LICENSE       # Project license file (MIT License)
```

---

## How It Works

- The `geo.json` dataset is loaded into memory at startup.
- `/closest` computes the **true nearest point** using Haversine distance.
- Debug logging shows the first `NEIGHBOR_CANDIDATES` points examined.
- Responses are JSON-encoded with `Content-Type: application/json`.

---

## Notes

- Suitable for datasets up to ~1 million points.  
- For larger datasets, consider using a spatial database (e.g., PostGIS) or optimized geospatial indexing.  
- All responses are JSON objects representing the nearest feature’s geographical attributes.

---

## License

MIT License