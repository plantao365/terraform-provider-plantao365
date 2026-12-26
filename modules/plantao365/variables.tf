variable "roles" {
  description = "Papéis a gerenciar, por nome. Os papéis que já existem (ex.: Gestor, Membro) podem ser usados sem declarar."
  type = map(object({
    description = optional(string, "")
    permissions = set(string)
    is_default  = optional(bool)
  }))
  default = {}
}

variable "users" {
  description = "Pessoas, por e-mail em minúsculas. Remover daqui apenas desativa o usuário."
  type = map(object({
    name        = string
    active      = optional(bool, true)
    global_role = optional(string)
  }))
  default = {}
}

variable "teams" {
  description = "Equipes, por nome, com parâmetros e membros (chave = e-mail declarado em var.users)."
  type = map(object({
    avatar        = optional(string)
    dashboard_url = optional(string)
    parameters = optional(object({
      allow_consecutive_shifts = optional(bool)
      include_pending_members  = optional(bool)
      generation_window_days   = optional(number)
    }))
    members = optional(map(object({
      role                     = optional(string, "Membro")
      participates_in_rotation = optional(bool, true)
      joined_at                = optional(string)
    })), {})
  }))
  default = {}
}

variable "audit_retention_days" {
  description = "Retenção da auditoria em dias. Nulo = não gerenciar."
  type        = number
  default     = null
}
