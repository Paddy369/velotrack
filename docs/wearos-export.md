# Exporting GPX Files from a OnePlus Watch (Wear OS)

VeloTrack was built and tested alongside GPX exports from a OnePlus Watch running Wear OS.

## Export Options

1. **Via Strava bulk export (`.fit.gz`) + Health Connect HR merge (recommended for OHealth)**
   - Connect **OHealth** -> **Profile** -> **Third-party accounts** -> **Strava**.
   - Note that OHealth sends GPS + altitude to Strava (`.fit.gz`) without heart rate, while sending 1-second heart rate to Health Connect (`.db`) without GPS routes.
   - Use the bundled converter to decode Strava `.fit.gz` tracks into GPX 1.1 and automatically merge matching 1-second heart rate samples from your Health Connect `.db`:
     ```bash
     python3 scripts/strava_fit_to_gpx.py my-data/strava_data \
       --health-db my-data/health_connect_export.db \
       --out imported-gpx
     ```
   - Add `--upload http://localhost:8080` to push all converted GPX tracks straight into VeloTrack (cycling activities automatically attach to your bike in the Garage when one bike exists, or pass `--bike "<name>"`).
2. **Direct Wear OS GPX recorder**
   - Apps such as **Ghostracer**, **Wear GPS Fix / GPX Recorder**, or **Outdooractive** record directly on the watch and let you export `.gpx` files straight to your phone.
3. **OHealth / Health Connect export (`.db` / `.zip`)**
   - In Android Settings -> **Health Connect** -> **Data and access** -> **Export data**, export your Health Connect database (`health_connect_export.db` inside the `.zip`).
   - Use the bundled converter to inspect sessions and convert any workouts with GPS routes (including heart rate, cadence, and power series) into GPX 1.1 files:
     ```bash
     python3 scripts/healthconnect_to_gpx.py path/to/health_connect_export.db --inspect
     python3 scripts/healthconnect_to_gpx.py path/to/health_connect_export.db --out imported-gpx
     # Or export and upload directly into a running VeloTrack instance:
     python3 scripts/healthconnect_to_gpx.py path/to/health_connect_export.db --upload http://localhost:8080
     ```

## Parser Notes for Wear OS Tracks

- **Namespace variations**: The GPX parser matches `hr`, `heartrate`, `cad`, `cadence`, `power`, and `watts` by local tag name regardless of XML namespace prefix (`gpxtpx:`, `ns3:`, etc.).
- **Missing first elevation**: Dual-engine Wear OS GPS sometimes writes the first 1–2 trackpoints before altitude locks. VeloTrack backfills missing leading elevations from the first valid sample so the elevation gain calculation does not count a jump from 0 m.
- **HR-only activities**: When no cycling power meter or cadence sensor is paired, power and cadence panels stay hidden and heart rate zones plus the HR overlay curve are rendered cleanly.

An anonymized example matching this format is included in `testdata/oneplus_watch_ride.gpx`.
