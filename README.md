# fastgitdiff

TUI para comparar estados de um repositório Git e abrir as diferenças com `git difftool`. Focada em Linux, também funciona em terminais via SSH, desde que a ferramenta escolhida funcione no ambiente utilizado.

## Instalação e uso

Baixe o binário Linux para sua arquitetura (`amd64` ou `arm64`) na página de releases do repositório. Dê permissão de execução e execute-o:

```sh
VERSION=$(curl -fsSL https://api.github.com/repos/obedecarvalho/fastgitdiff/releases/latest | grep '"tag_name":' | cut -d '"' -f 4)
curl -fL -o fastgitdiff "https://github.com/obedecarvalho/fastgitdiff/releases/download/${VERSION}/fastgitdiff-linux-${VERSION}-amd64"
```

```sh
chmod +x fastgitdiff-linux-VERSAO-amd64
./fastgitdiff-linux-VERSAO-amd64
```

Substitua `VERSAO` pela tag da release e, se necessário, `amd64` por `arm64`. Também é possível [compilar a partir do código-fonte](DEV.md#compilação-e-execução).

São necessários Git 2.43 ou superior e uma ferramenta de comparação configurada no Git. Para escolher outra ferramenta ou repositório:

```sh
./fastgitdiff-linux-VERSAO-amd64 --tool vimdiff /caminho/do/repositorio
```

Sem caminho, é usado o diretório atual. Consulte os [detalhes de uso e configuração](DOCS.md).

Use `--help` ou `-h` para ver a ajuda e `--version` para consultar a versão.

## Controles

| Tecla | Ação |
| --- | --- |
| Tab | Alternar o foco entre seletores e lista de arquivos |
| Enter | Abrir seletor ou arquivo selecionado |
| Setas / PgUp / PgDn | Navegar pelas opções e arquivos |
| Esc | Voltar ou sair da edição do filtro |
| / | Filtrar arquivos por caminho |
| a | Abrir todos os arquivos em uma comparação de diretórios |
| x | Inverter os lados da comparação |
| c | Limpar as seleções |
| r | Atualizar as estatísticas |
| q | Sair |

## Documentação

- [Uso, comparações e configuração](DOCS.md)
- [Compilação e desenvolvimento](DEV.md)
