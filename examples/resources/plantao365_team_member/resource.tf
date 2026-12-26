data "plantao365_role" "manager" {
  name = "Gestor"
}

resource "plantao365_team_member" "ana" {
  team_id = plantao365_team.noc.id
  user_id = plantao365_user.ana.id
  role_id = data.plantao365_role.manager.id
}
