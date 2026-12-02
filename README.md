# 1BRC em Go

Projeto de estudo para **praticar Go**, inspirado no
[One Billion Row Challenge (1BRC)](https://github.com/gunnarmorling/1brc).

O desafio é ler um arquivo de texto com medições de temperatura de várias
estações meteorológicas e calcular, para cada estação, a temperatura
**mínima**, **média** e **máxima**, o mais rápido possível.

Não é um projeto de produção. O objetivo é explorar a linguagem: leitura de
arquivos, `bufio`, maps, structs, parsing de strings e, futuramente,
otimizações e concorrência.

## Estrutura

| Arquivo            | Descrição                                                       |
| ------------------ | --------------------------------------------------------------- |
| `main.go`          | Lê o `measurements.txt`, agrega os dados e imprime o resultado. |
| `create.py`        | Gera o `measurements.txt` com dados aleatórios.                 |
| `data.csv`         | Lista de nomes de estações usada pelo `create.py`.              |
| `measurements.txt` | Arquivo gerado (não versionado).                                |

## Formato dos dados

Cada linha do `measurements.txt` tem o nome da estação e a temperatura,
separados por `;`:

```
Nova Kakhovka;-85.1
Callao;-53.7
Leonding;85.3
```

As temperaturas vão de `-99.9` a `99.9`, com uma casa decimal.

## Pré-requisitos

- [Go](https://go.dev/dl/) (versão definida no `go.mod`)
- [uv](https://docs.astral.sh/uv/) para rodar o script Python

## Como rodar

### 1. Gerar o arquivo de medições

```sh
uv run create.py 10000
```

O argumento é o número de linhas a gerar. Dá para usar underscore em números
grandes, como `1_000_000_000` para um bilhão de linhas.

> **Observação:** o script grava em lotes de 10.000 linhas, então use
> múltiplos de 10.000. Valores menores geram um arquivo vazio.

### 2. Processar as medições

```sh
go run main.go
```

A saída lista as estações em ordem alfabética, no formato
`estação=mínima/média/máxima`, seguida do tempo de execução:

```
{ Abha=-23.0/18.0/59.2, Abidjan=-16.2/26.0/67.3, ... }
12.345ms
```

## Créditos

- Desafio original: [gunnarmorling/1brc](https://github.com/gunnarmorling/1brc)
- `data.csv` adaptado de [simplemaps.com](https://simplemaps.com/data/world-cities), licenciado sob [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
