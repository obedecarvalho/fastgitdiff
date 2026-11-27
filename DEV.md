# Desenvolvimento

## Requisitos

Linux, Go 1.24 ou superior, Git 2.43 ou superior e acesso à internet para baixar as dependências na primeira compilação. Instale `just` para usar as tarefas abaixo.

## Compilação e execução

Na raiz do projeto:

```sh
just build
./bin/fastgitdiff
```

Também é possível executar sem criar um binário com `just run` ou `just run /caminho/do/repositorio`. Sem `just`, use `go build -o bin/fastgitdiff .` ou `go run .`.

Compilações locais exibem a versão `dev`; nas releases, a versão corresponde à tag.

## Testes e verificações

Execute os testes com `just test` ou `go test -v ./...`. Use `just vet` para análise estática, `just fmt` para formatar o código e `just check` para verificar a formatação, executar a análise estática e rodar os testes. Use `just --list` para listar as tarefas disponíveis.

O GitHub Actions executa as verificações em pushes para `master` e pull requests direcionados a ela.

## Releases

Ao enviar uma tag, o GitHub Actions verifica a formatação, executa a análise estática e os testes, compila binários Linux para AMD64 e ARM64 e cria uma release com eles.
