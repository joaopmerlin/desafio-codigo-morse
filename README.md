# Code Challenge: Código Morse

## Objetivo

Este projeto implementa um programa de linha de comando (CLI) em Go que traduz mensagens em código Morse para texto legível. O programa aceita uma string de código Morse como argumento e retorna a tradução no terminal.

## Descrição Técnica

- Desenvolvido em Go, sem dependências externas.
- Recebe o código Morse via argumento de linha de comando.
- Traduz o código Morse para texto, ignorando espaços extras.
- Um espaço separa letras, três espaços separam palavras.
- Suporte para letras (A-Z) e números (0-9), conforme tabela do desafio.
- Testes unitários disponíveis para garantir o funcionamento correto.

## Como Executar

1. Certifique-se de ter o Go instalado.
2. Clone o repositório.
3. Execute o comando abaixo, passando a mensagem em código Morse entre aspas:

```bash
go run ./cmd/morse-code ".... . -.--   .--- ..- -.. ."
```

Saída esperada:
```
HEY JUDE
```

## Como Buildar e Rodar Nativamente

1. Certifique-se de ter o Go instalado.
2. Clone o repositório.
3. Compile o programa:

```bash
go build -o morse-code ./cmd/morse-code
```

4. Execute o binário gerado, passando a mensagem em código Morse entre aspas:

```bash
./morse-code ".... . -.--   .--- ..- -.. ."
```

Saída esperada:
```
HEY JUDE
```

## Como Testar

Para rodar os testes unitários:

```bash
go test ./internal/morse
```
