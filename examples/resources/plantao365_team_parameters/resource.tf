resource "plantao365_team_parameters" "noc" {
  team_id                  = plantao365_team.noc.id
  allow_consecutive_shifts = false
  include_pending_members  = false
  generation_window_days   = 60
}
