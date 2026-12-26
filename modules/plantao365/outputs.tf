output "role_ids" {
  description = "Ids dos papéis criados ou referenciados, por nome."
  value       = local.role_ids
}

output "team_ids" {
  description = "Ids das equipes, por nome."
  value       = { for name, t in plantao365_team.this : name => t.id }
}

output "user_ids" {
  description = "Ids dos usuários, por e-mail."
  value       = { for email, u in plantao365_user.this : email => u.id }
}
