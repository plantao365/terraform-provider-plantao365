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

O repositório ainda não tem release automático nem publicação no Terraform Registry.
