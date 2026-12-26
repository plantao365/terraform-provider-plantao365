# CLAUDE.md

Provider Terraform do Plantão365; o módulo fica em [`terraform-plantao365-config`](https://github.com/plantao365/terraform-plantao365-config). Visão geral no [README](README.md); contribuição no [CONTRIBUTING](CONTRIBUTING.md).

## Idioma

- Código, nomes de recursos e atributos em inglês; texto para o usuário (descrições, mensagens de erro), comentários, testes, commits e docs em pt-BR.

## API do core: fonte única no `app`

Não presuma contrato. Antes de criar ou alterar um recurso, leia o `router.ts` e o `service.ts` do módulo em [`plantao365/app`](https://github.com/plantao365/app) (`apps/api/src`). Via CLI: `gh api repos/plantao365/app/contents/<caminho> -H "Accept: application/vnd.github.raw"`. Permissões: [`docs/permissions.md`](https://github.com/plantao365/app/blob/main/docs/permissions.md).

## Provider

- `terraform-plugin-framework`; um arquivo por recurso, na raiz.
- HTTP só por `client.go` (Bearer, `X-Requested-With`, `X-Team-Id`, erros tipados).
- `Read` remove do estado o que não existe mais (`notFound`).
- Atributo que o servidor muda sozinho não usa `UseStateForUnknown`.
- Recurso novo atualiza: `provider.go`, o módulo [`terraform-plantao365-config`](https://github.com/plantao365/terraform-plantao365-config), `examples/basic`, tabela do README e wiki.

## Teste

- `go vet ./... && go test ./...`; `terraform fmt -check -recursive`.
- Mudança em recurso: testar contra uma API local (`apply`, `plan` sem diferenças, alteração, `import`, `destroy`, `apply` de novo), com `dev_overrides`.
- Nunca aponte testes para produção. Nunca commite `.env`, token, `*.tfstate` ou `*.tfvars`.
