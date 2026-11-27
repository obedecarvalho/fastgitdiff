# Documentação do fastgitdiff

## Uso e opções

```sh
fastgitdiff [--tool nome] [caminho-do-repositorio]
```

Sem caminho, o programa usa o diretório atual. Repositórios bare não são suportados. Use `--tool` para escolher uma ferramenta reconhecida pelo Git, por exemplo `--tool vimdiff`; informe o nome da ferramenta, não o caminho do executável. Sem essa opção, o Git usa `diff.tool` ou `merge.tool` de sua configuração. Para comparar todos os arquivos de uma vez, a ferramenta precisa suportar comparação de diretórios (`git difftool --dir-diff`).

Use `--help` ou `-h` para exibir a ajuda, incluindo a versão. Use `--version` para exibir apenas o nome e a versão do programa.

## Comparações e navegação

Use Tab para alternar entre os dois seletores e a lista de arquivos; Enter abre o seletor ou o arquivo selecionado. Os estados locais aparecem diretamente no seletor; branches, commits, remotas e tags são agrupados por tipo. Dentro de um grupo, digite para buscar por nome, hash ou assunto. Use as setas e PgUp/PgDn para navegar e Esc para voltar à lista principal. A busca de commits percorre o histórico de branches e tags locais e do HEAD; branches remotas também aparecem como referências, sem executar fetch.

As buscas e o filtro de arquivos são fuzzy: os caracteres digitados precisam aparecer na mesma ordem, sem diferenciar maiúsculas de minúsculas. Use `/` para filtrar arquivos; Enter ou Esc sai da edição do filtro.

Exemplos de comparação:

- **HEAD → Staged:** alterações preparadas para commit.
- **Staged → Diretório de trabalho:** alterações ainda não preparadas.
- **Branch → Branch:** compara diretamente os estados, não o ancestral comum.

Pressione `a` para abrir todos os arquivos em uma única comparação de diretórios, ignorando o filtro. A interface é suspensa enquanto o difftool executa e retomada ao terminar. Algumas combinações de estados iguais não produzem uma comparação e são indicadas na interface. Consulte a [lista de controles](README.md#controles).

## Estatísticas e limitações

Os totais sempre se referem à comparação inteira, independentemente do filtro; arquivos binários não têm contagem de linhas. Os resultados não são atualizados automaticamente: pressione `r` para recalculá-los. O difftool usa o estado atual quando é aberto, que pode ter mudado desde o último cálculo.

O comportamento de renomeações e outras opções segue a configuração do Git. Arquivos não rastreados não aparecem, seguindo o padrão de `git diff` e `git difftool`.
