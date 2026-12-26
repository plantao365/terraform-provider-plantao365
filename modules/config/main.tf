locals {
  memberships = merge([
    for team, t in var.teams : {
      for email, m in t.members : "${team}/${email}" => merge(m, { team = team, email = email })
    }
  ]...)

  referenced_roles = toset(concat(
    [for m in local.memberships : m.role],
    [for u in var.users : u.global_role if u.global_role != null],
  ))

  role_ids = merge(
    { for name, r in data.plantao365_role.existing : name => r.id },
    { for name, r in plantao365_role.this : name => r.id },
  )
}

resource "plantao365_role" "this" {
  for_each = var.roles

  name        = each.key
  description = each.value.description
  permissions = each.value.permissions
  is_default  = each.value.is_default
}

data "plantao365_role" "existing" {
  for_each = setsubtract(local.referenced_roles, keys(var.roles))

  name = each.key
}

resource "plantao365_user" "this" {
  for_each = var.users

  email   = each.key
  name    = each.value.name
  active  = each.value.active
  role_id = each.value.global_role == null ? null : local.role_ids[each.value.global_role]
}

resource "plantao365_team" "this" {
  for_each = var.teams

  name          = each.key
  avatar        = each.value.avatar
  dashboard_url = each.value.dashboard_url
}

resource "plantao365_team_parameters" "this" {
  for_each = { for name, t in var.teams : name => t.parameters if t.parameters != null }

  team_id                  = plantao365_team.this[each.key].id
  allow_consecutive_shifts = each.value.allow_consecutive_shifts
  include_pending_members  = each.value.include_pending_members
  generation_window_days   = each.value.generation_window_days
}

resource "plantao365_team_member" "this" {
  for_each = local.memberships

  team_id                  = plantao365_team.this[each.value.team].id
  user_id                  = plantao365_user.this[each.value.email].id
  role_id                  = local.role_ids[each.value.role]
  participates_in_rotation = each.value.participates_in_rotation
  joined_at                = each.value.joined_at
}

resource "plantao365_audit_retention" "this" {
  count = var.audit_retention_days == null ? 0 : 1

  days = var.audit_retention_days
}
