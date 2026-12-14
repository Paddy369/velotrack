# Exporting GPX Files from a OnePlus Watch (Wear OS)

VeloTrack was built and tested alongside GPX exports from a OnePlus Watch running Wear OS.

## Export Options

1. **Via Strava / Komoot sync (easiest)**
   - Connect **OHealth** -> **Profile** -> **Third-party accounts** -> **Strava** (or sync via Health Connect).
   - Open the synced activity on Strava web and select **Export GPX**.
2. **Direct Wear OS GPX recorder**
   - Apps such as **Ghostracer**, **Wear GPS Fix / GPX Recorder**, or **Outdooractive** record directly on the watch and let you export `.gpx` files straight to your phone.
3. **OHealth / Health Connect export**
   - Exported files typically use `ns3:TrackPointExtension` (or `gpxtpx:TrackPointExtension`) for optical heart rate and include activity types like `Outdoor Cycling`, `Outdoor Running`, or `Hiking`.

## Parser Notes for Wear OS Tracks

- **Namespace variations**: The GPX parser matches `hr`, `heartrate`, `cad`, `cadence`, `power`, and `watts` by local tag name regardless of XML namespace prefix (`gpxtpx:`, `ns3:`, etc.).
- **Missing first elevation**: Dual-engine Wear OS GPS sometimes writes the first 1–2 trackpoints before altitude locks. VeloTrack backfills missing leading elevations from the first valid sample so the elevation gain calculation does not count a jump from 0 m.
- **HR-only activities**: When no cycling power meter or cadence sensor is paired, power and cadence panels stay hidden and heart rate zones plus the HR overlay curve are rendered cleanly.

An anonymized example matching this format is included in `testdata/oneplus_watch_ride.gpx`.
