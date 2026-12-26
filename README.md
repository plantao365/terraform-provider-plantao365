# terraform-provider-plantao365

Provider e módulo Terraform do [Plantão365](https://github.com/plantao365/app): papéis, permissões, usuários, equipes, membros e parâmetros como código.

Requer uma versão do app com tokens de API ([plantao365/app#180](https://github.com/plantao365/app/pull/180)).

## Token de API

Só Admin cria tokens. O segredo aparece uma única vez. Exemplo em PowerShell, com a master key:

```powershell
$url = 'https://plantao.exemplo.com'
$h = @{ 'X-Requested-With' = 'plantao360' }
$cred = Get-Credential
$login = @{ username = $cred.UserName; password = $cred.GetNetworkCredential().Password } | ConvertTo-Json
Invoke-RestMethod "$url/auth/master-login" -Method Post -Headers $h -ContentType 'application/json' -Body $login -SessionVariable s
$admin = (Invoke-RestMethod "$url/api/roles" -WebSession $s | Where-Object systemKey -eq 'admin').id
$token = Invoke-RestMethod "$url/api/api-tokens" -Method Post -Headers $h -WebSession $s -ContentType 'application/json' -Body (@{ name = 'terraform'; roleId = $admin; expiresInDays = 365 } | ConvertTo-Json)
$env:PLANTAO365_ENDPOINT = $url
$env:PLANTAO365_TOKEN = $token.token
```

Revogar: `DELETE /api/api-tokens/{id}`.

## Instalação

Ainda não publicado no Terraform Registry. Compile (Go 1.25+) e aponte o Terraform para o binário:

```powershell
go build -o bin/ .
```

`dev.tfrc`:

```hcl
provider_installation {
  dev_overrides {
    "plantao365/plantao365" = "C:/caminho/para/terraform-provider-plantao365/bin"
  }
  direct {}
}
```

```powershell
$env:TF_CLI_CONFIG_FILE = "$PWD/dev.tfrc"
```

Com `dev_overrides` não é preciso `terraform init` para o provider; módulo local exige `terraform init`.

## Uso

Ver [`examples/basic`](examples/basic/main.tf) e o módulo [`modules/plantao365`](modules/plantao365).

| Tipo | Nome | Import |
| --- | --- | --- |
| resource | `plantao365_role` | id |
| resource | `plantao365_team` | id |
| resource | `plantao365_user` | id ou e-mail |
| resource | `plantao365_team_member` | `team_id/user_id` |
| resource | `plantao365_team_parameters` | team_id |
| resource | `plantao365_audit_retention` | não precisa: `apply` sobrescreve |
| data | `plantao365_role` (por nome), `plantao365_permissions` | |

## Comportamentos

- **Permissões** são definidas pelo código do app e plugins; o Terraform só as concede a papéis.
- **Vínculo novo é um convite**: fica `pending` até a pessoa aceitar, e ela recebe e-mail.
- **Usuário não é excluído**: `destroy` desativa. Um `apply` posterior reativa.
- **Parâmetros e retenção**: `destroy` só remove do estado.
- **Proteções da API continuam valendo**: último gestor, equipe com escalas, membro com plantões. O `apply` falha com a mensagem da API.
- Tirar do rodízio quem tem plantão publicado exige confirmação e deve ser feito pela tela.
