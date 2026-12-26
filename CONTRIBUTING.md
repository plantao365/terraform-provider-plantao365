# Contribuindo

## Fluxo

1. Todo o trabalho entra na branch `main` por pull request.
2. Antes de abrir PR ou fazer push, rode:
   ```bash
   gofmt -l . && go vet ./... && go test ./... && go build -o bin/ .
   terraform fmt -check -recursive
   ```
3. Mantenha mudanças pequenas e com testes (`*_test.go` ao lado do código).
4. Faça o merge do PR com **merge commit**, sem squash.

Precisa de um endpoint novo na API? O PR vai primeiro no [`plantao365/app`](https://github.com/plantao365/app); o daqui informa a versão mínima no README.

## Ambiente local

Suba o Plantão365 (veja o [README do app](https://github.com/plantao365/app#começando)), crie um [token de API](https://github.com/plantao365/terraform-provider-plantao365/wiki/Token-de-API) e aponte o Terraform para o binário local com `dev_overrides` ([Instalação](https://github.com/plantao365/terraform-provider-plantao365/wiki/Instalacao)).

## Convenções

- Código em inglês; texto para o usuário, comentários, nomes de teste, commits e docs em pt-BR.
- Detalhes do provider no [CLAUDE.md](CLAUDE.md).

## Commits

Cada commit segue **Gitmoji + Conventional Commits**, o mesmo padrão do app:

```
<gitmoji> tipo(escopo): descrição curta no imperativo
```

- Assunto com no máximo 100 caracteres.
- `tipo`: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`, `build`, `perf`.
- `escopo`: `provider`, `module`, `ci`, etc.

Exemplos:

```
✨ feat(provider): adiciona recurso de feriados
🐛 fix(module): corrige papel referenciado só em membros
📝 docs: atualiza instalação
```

## Versionamento e release

| Gitmoji                        | Versão      |
| ------------------------------ | ----------- |
| 💥 (breaking change)           | major       |
| ✨ (funcionalidade)            | minor       |
| 🐛, 🚑️, 🔒️                     | patch       |
| demais (📝 ♻️ ✅ 🔧 …)          | sem release |

A cada push em `main`, o [ci](.github/workflows/ci.yml) valida e roda o semantic-release, que cria a tag `vX.Y.Z` e chama o GoReleaser para publicar o GitHub Release com os binários, o manifest e os checksums assinados. O Terraform Registry detecta o release sozinho.

Sem o secret `GPG_PRIVATE_KEY` o release é pulado. Se o GoReleaser falhar depois de a tag ser criada, apague a tag e rode o workflow de novo.

Depois de mudar um schema, regenere a documentação do Registry:

```bash
go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest generate --provider-name plantao365
```

### Configuração única do Terraform Registry

1. Gere uma chave GPG **RSA** (o Registry não aceita o padrão ECC): `gpg --full-generate-key`.
2. Grave os secrets:
   ```bash
   gpg --armor --export-secret-keys <ID> | gh secret set GPG_PRIVATE_KEY --repo plantao365/terraform-provider-plantao365
   gh secret set PASSPHRASE --repo plantao365/terraform-provider-plantao365
   ```
3. Entre no [HCP Terraform](https://app.terraform.io), na organização `plantao365`, e instale o app **Terraform Cloud** na organização `plantao365` do GitHub, com acesso a este repositório.
4. Em **Registry › Public Namespaces**, reivindique o namespace `plantao365` e, em **Settings › New GPG Key**, cadastre a chave pública (`gpg --armor --export <ID>`).
5. Depois do primeiro release, use **Publish › Provider** e escolha este repositório (categoria `Utility`). Os releases seguintes são publicados sozinhos.

Guarde a chave privada e a senha em um cofre. Nunca as commite.
