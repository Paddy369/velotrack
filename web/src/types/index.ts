export interface Split {
  km_index: number
  distance_km: number
  duration_sec: number
  avg_speed_kmh: number
  elevation_diff_m: number
}

export interface GeoPoint {
  lat: number
  lon: number
  elevation_m: number
  distance_km: number
  grade_pct: number
  speed_kmh: number
  heart_rate_bpm?: number
  cadence_rpm?: number
  power_watts?: number
}

export interface ZoneBucket {
  label: string
  duration_sec: number
  percentage: number
}

export interface SensorSummary {
  avg_heart_rate_bpm: number
  max_heart_rate_bpm: number
  avg_cadence_rpm: number
  avg_power_watts: number
  max_power_watts: number
  hr_zones: ZoneBucket[]
  power_zones: ZoneBucket[]
}

export interface HeatmapRoute {
  id: string
  title: string
  activity_type: string
  started_at: string
  distance_km: number
  points: GeoPoint[]
}

export interface SplitDelta {
  km_index: number
  base_duration_sec: number
  target_duration_sec: number
  delta_sec: number
  cumulative_delta_sec: number
  speed_diff_kmh: number
}

export interface CompareResponse {
  base_ride: RideDetail
  target_ride: RideDetail
  distance_diff_km: number
  moving_time_diff_sec: number
  avg_speed_diff_kmh: number
  elevation_gain_diff_m: number
  faster_ride_id: string
  split_deltas: SplitDelta[]
}

export interface Climb {
  index: number
  start_km: number
  end_km: number
  length_m: number
  elevation_gain_m: number
  avg_grade_pct: number
  max_grade_pct: number
  category: string
}

export interface BikeComponent {
  id: string
  bike_id: string
  name: string
  component_type: string
  distance_km: number
  max_distance_km: number
  installed_at: string
}

export interface Bike {
  id: string
  name: string
  brand: string
  model: string
  bike_type: string
  weight_kg: number
  total_distance_km: number
  created_at: string
  components: BikeComponent[]
}

export interface RideSummary {
  id: string
  title: string
  description: string
  activity_type: string
  device_name: string
  bike_id?: string
  started_at: string
  distance_km: number
  moving_time_sec: number
  elapsed_time_sec: number
  elevation_gain_m: number
  elevation_loss_m: number
  avg_speed_kmh: number
  max_speed_kmh: number
  created_at: string
}

export interface RideDetail extends RideSummary {
  km_splits: Split[]
  simplified_route: GeoPoint[]
  climbs: Climb[]
  sensors?: SensorSummary
}
