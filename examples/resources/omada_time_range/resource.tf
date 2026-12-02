resource "omada_time_range" "office_hours" {
  name = "Office hours"

  periods = [
    { day = "monday", start = "08:00", end = "18:00" },
    { day = "tuesday", start = "08:00", end = "18:00" },
    { day = "saturday", start = "09:30", end = "13:00" },
  ]
}
