terraform {
  required_providers {
    plantao365 = {
      source = "plantao365/plantao365"
    }
  }
}

# endpoint e token vêm de PLANTAO365_ENDPOINT e PLANTAO365_TOKEN.
provider "plantao365" {}

module "config" {
  source  = "plantao365/config/plantao365"
  version = "~> 1.0"

  roles = {
    "Plantonista Sênior" = {
      description = "Membro que também aprova trocas"
      permissions = ["team:view", "schedule:view", "schedule:view-own", "swap:view-team", "swap:approve"]
    }
  }

  users = {
    "ana@example.com"   = { name = "Ana" }
    "bruno@example.com" = { name = "Bruno" }
  }

  teams = {
    "NOC" = {
      avatar = "🛰️"
      parameters = {
        allow_consecutive_shifts = false
        generation_window_days   = 60
      }
      members = {
        "ana@example.com"   = { role = "Gestor" }
        "bruno@example.com" = { role = "Plantonista Sênior" }
      }
    }
  }

  audit_retention_days = 180
}
