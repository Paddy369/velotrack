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

export interface RideSummary {
  id: string
  title: string
  description: string
  activity_type: string
  device_name: string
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
}
