# Desafio Multithreading e APIs em Go

Este projeto é um desafio prático de **concorrência em Go**, focado em demonstrar o uso de Goroutines, Channels e Select para otimizar requisições HTTP.

O objetivo é consultar duas APIs de CEP simultaneamente e acatar a resposta daquela que for mais rápida, descartando a mais lenta.

## 📋 Requisitos do Desafio

1.  Fazer requisições simultâneas para:
    * `https://brasilapi.com.br/api/cep/v1/{cep}`
    * `http://viacep.com.br/ws/{cep}/json/`
2.  Acatar a API que entregar a resposta mais rápida.
3.  Exibir no terminal os dados do endereço e qual API enviou a resposta.
4.  Limitar o tempo de resposta a **1 segundo**. Caso contrário, exibir erro de timeout.

## 🚀 Tecnologias e Conceitos

* **Go (Golang)**: Linguagem principal.
* **Goroutines**: Para execução concorrente das requisições (Multithreading leve).
* **Channels**: Para comunicação segura entre as Goroutines e a thread principal.
* **Select**: Para gerenciar a "corrida" (race) entre as respostas e o timeout.
* **Standard Library**: Apenas pacotes padrões (`net/http`, `time`, `encoding/json`).

## ⚙️ Como Rodar

### Pré-requisitos
* [Go](https://go.dev/dl/) instalado (versão 1.18+ recomendada).

### Passo a passo

1. Clone o repositório:
   ```bash
   git clone https://github.com/JoaoJorgedosAnjos/multithreadingGoExpert
   cd multithreadingGoExpert

    Execute o projeto:
    Bash

    go run main.go

## 🧪 Saída Esperada

###  de Sucesso (uma das APIs responde em < 1s):
```Bash

Winning API: BrasilAPI
Payload: {"cep":"01153000","state":"SP","city":"São Paulo",...}
```
## Cenário de Timeout (nenhuma responde em 1s):
```Bash

Erro: Timeout. Nenhuma API respondeu em 1 segundo..
```
## 🧠 Decisões de Arquitetura

Simplicidade (KISS): Não foi utilizada nenhuma biblioteca externa.

Descarte Implícito: O programa encerra a execução assim que a primeira resposta é processada (main termina). Isso cancela automaticamente a Goroutine mais lenta, evitando o uso desnecessário de complexidade com context.WithCancel para um CLI simples.