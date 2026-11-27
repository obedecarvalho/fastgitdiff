# fastgitdiff

TUI para comparar estados de um repositório Git e abrir as diferenças com `git difftool`. Focada em Linux, funciona também em terminais via SSH; a ferramenta escolhida precisa funcionar no ambiente utilizado.

## Requisitos e instalação

- Go 1.24 ou superior para compilar.
- Git 2.43 ou superior.
- Uma ferramenta configurada no Git. Para abrir todos os arquivos, ela precisa suportar comparação de diretórios (`git difftool --dir-diff`).

```sh
go build -o bin/fastgitdiff .
./bin/fastgitdiff [-tool nome] [caminho-do-repositorio]
```

Sem caminho, usa o diretório atual. `-tool` é o nome reconhecido pelo Git, por exemplo `-tool vimdiff`, não o caminho do executável. Sem essa opção, usa `diff.tool` ou `merge.tool` da configuração do Git. Repositórios bare não são suportados.

## Uso

Use Tab para alternar entre os dois seletores e a lista de arquivos; Enter abre o seletor ou o arquivo selecionado. Os estados locais aparecem diretamente no seletor; branches, commits, remotas e tags são agrupados por tipo. Dentro de um grupo, digite para buscar por nome, hash ou assunto. Use as setas e PgUp/PgDn para navegar e Esc para voltar à lista principal. A busca de commits percorre o histórico de branches e tags locais e do HEAD; branches remotas também aparecem como referências, sem executar fetch.

As buscas e o filtro de arquivos são fuzzy: os caracteres digitados precisam aparecer na mesma ordem, sem diferenciar maiúsculas de minúsculas.

- **HEAD → Staged:** alterações preparadas para commit.
- **Staged → Diretório de trabalho:** alterações ainda não preparadas.
- **Branch → Branch:** compara diretamente os estados, não o ancestral comum.
- **/** filtra arquivos por caminho; Enter ou Esc sai da edição do filtro.
- **a** abre todos os arquivos em uma única comparação de diretórios, ignorando o filtro.
- **x** inverte os lados; **c** limpa as seleções; **r** atualiza os stats; **q** sai.

Os totais sempre se referem à comparação inteira, independentemente do filtro; arquivos binários não têm contagem de linhas. Os resultados não são atualizados automaticamente: o difftool usa o estado atual quando é aberto, que pode ter mudado desde o último cálculo. O comportamento de renomeações e outras opções segue a configuração do Git. Arquivos não rastreados não aparecem, seguindo o padrão de `git diff` e `git difftool`.

A TUI é suspensa enquanto o difftool executa e retomada ao terminar. Caso a ferramenta não suporte diretórios, escolha outra para usar a ação de abrir todos. Algumas combinações de estados iguais não produzem uma comparação e são indicadas na interface.

## Testes

```sh
go test ./...
```

O GitHub Actions verifica a formatação, executa `go vet` e roda os testes em pushes para a branch `master` e pull requests direcionados a ela. Ao enviar uma tag, também compila binários Linux para AMD64 e ARM64 e cria uma release no GitHub.
