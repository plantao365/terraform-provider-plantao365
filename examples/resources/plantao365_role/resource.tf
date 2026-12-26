resource "plantao365_role" "senior" {
  name        = "Plantonista Sênior"
  description = "Membro que também aprova trocas"
  permissions = ["team:view", "schedule:view", "schedule:view-own", "swap:view-team", "swap:approve"]
}
