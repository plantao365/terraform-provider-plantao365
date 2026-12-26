<p align="center"><img src="docs/terraform-icon.png" width="96" alt="Plantão365 + Terraform" /></p>

# Terraform: provider do Plantão365

[![ci](https://github.com/plantao365/terraform-provider-plantao365/actions/workflows/ci.yml/badge.svg)](https://github.com/plantao365/terraform-provider-plantao365/actions/workflows/ci.yml)

Configura o [Plantão365](https://github.com/plantao365/app) como código: papéis e permissões, usuários, equipes, membros, parâmetros das equipes e retenção da auditoria.

Publicado no Terraform Registry: [`plantao365/plantao365`](https://registry.terraform.io/providers/plantao365/plantao365/latest). O `terraform init` baixa o provider.

Uso detalhado na **[wiki](https://github.com/plantao365/terraform-provider-plantao365/wiki)**:

- [Instalação](https://github.com/plantao365/terraform-provider-plantao365/wiki/Instalacao)
- [Token de API](https://github.com/plantao365/terraform-provider-plantao365/wiki/Token-de-API)
- [Uso e recursos](https://github.com/plantao365/terraform-provider-plantao365/wiki/Uso-e-Recursos)

## Requisitos

- Plantão365 **2.16.0 ou mais novo** (tokens de API).
- Terraform 1.5 ou mais novo.
- Go 1.25 ou mais novo, só para compilar a partir do código.
- Um [token de API](https://github.com/plantao365/terraform-provider-plantao365/wiki/Token-de-API).

## Exemplo

```hcl
terraform {
  required_providers {
    plantao365 = { source = "plantao365/plantao365" }
  }
}

# endpoint e token vêm de PLANTAO365_ENDPOINT e PLANTAO365_TOKEN.
provider "plantao365" {}

module "config" {
  source  = "plantao365/config/plantao365"
  version = "~> 1.0"

  users = { "ana@example.com" = { name = "Ana" } }
  teams = { "NOC" = { members = { "ana@example.com" = { role = "Gestor" } } } }
}
```

Exemplo completo em [`examples/basic`](examples/basic/main.tf).

## Recursos

| Tipo | Nome | Import |
| --- | --- | --- |
| resource | `plantao365_role` | id |
| resource | `plantao365_team` | id |
| resource | `plantao365_user` | id ou e-mail |
| resource | `plantao365_team_member` | `team_id/user_id` |
| resource | `plantao365_team_parameters` | team_id |
| resource | `plantao365_audit_retention` | não precisa: `apply` sobrescreve |
| data | `plantao365_role` (por nome), `plantao365_permissions` | |

## Comportamento

- **Permissões** são definidas pelo código do app e dos plugins; o Terraform só as concede a papéis.
- **Vínculo novo é um convite**: fica `pending` até a pessoa aceitar, e ela recebe e-mail.
- **Usuário não é excluído**: `destroy` desativa. Um `apply` posterior reativa.
- **Parâmetros e retenção**: `destroy` só remove do estado.
- **Proteções da API continuam valendo** (último gestor, equipe com escalas, membro com plantões): o `apply` falha com a mensagem da API.
- Tirar do rodízio quem tem plantão publicado exige confirmação e deve ser feito pela tela.
- O estado do Terraform guarda e-mails e nomes: use um backend com acesso restrito.

## Estrutura

| Caminho | Papel |
| --- | --- |
| `*.go` | provider `plantao365` (terraform-plugin-framework) |
| `examples/basic` | exemplo de uso do [módulo `plantao365/config`](https://registry.terraform.io/modules/plantao365/config/plantao365/latest) ([repositório](https://github.com/plantao365/terraform-plantao365-config)) |
| `docs/` | ícone |

## Desenvolvimento

```bash
go vet ./... && go test ./... && go build -o bin/ .
terraform fmt -check -recursive
```

Fluxo de contribuição no [CONTRIBUTING](CONTRIBUTING.md); convenções no [CLAUDE.md](CLAUDE.md).

## Licença

Distribuído sob a [GNU Affero General Public License v3.0](LICENSE) (`AGPL-3.0-only`).
