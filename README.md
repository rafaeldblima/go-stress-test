# Go Stress Test

Sistema CLI em Go para realizar testes de carga em serviços web.

## Funcionalidades

- Realiza testes de carga em qualquer URL HTTP/HTTPS
- Controle de concorrência para simular múltiplos usuários simultâneos
- Relatório detalhado com métricas de performance
- Containerizado com Docker para fácil execução

## Parâmetros

- `--url`: URL do serviço a ser testado (obrigatório)
- `--requests`: Número total de requisições (obrigatório)
- `--concurrency`: Número de chamadas simultâneas (padrão: 1)

## Instalação e Uso

### Opção 1: Executar com Docker (Recomendado)

#### 1. Construir a imagem Docker

```bash
docker build -t go-stress-test .
```

#### 2. Executar o teste de carga

```bash
docker run go-stress-test --url=http://google.com --requests=1000 --concurrency=10
```

### Opção 2: Executar localmente

#### 1. Compilar a aplicação

```bash
go build -o stress-test main.go
```

#### 2. Executar o teste de carga

```bash
./stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Exemplos de Uso

### Teste básico com baixa concorrência

```bash
docker run go-stress-test --url=https://jsonplaceholder.typicode.com/posts --requests=100 --concurrency=5
```

### Teste de carga intenso

```bash
docker run go-stress-test --url=https://api.exemplo.com/health --requests=10000 --concurrency=100
```

### Teste em servidor local

```bash
docker run go-stress-test --url=http://host.docker.internal:8080/api --requests=500 --concurrency=20
```

## Relatório Gerado

O sistema gera um relatório completo com as seguintes informações:

- **Tempo total gasto**: Duração total da execução do teste
- **Quantidade total de requests**: Número de requisições realizadas
- **Requests com status 200**: Quantidade de requisições bem-sucedidas
- **Distribuição de códigos HTTP**: Detalhamento de todos os códigos de status retornados com percentuais

### Exemplo de Relatório

```
============================================================
RELATÓRIO DE TESTE DE CARGA
============================================================
Tempo total gasto: 5.234s
Quantidade total de requests: 1000
Requests com status 200 (Sucesso): 980

Distribuição de códigos de status HTTP:
------------------------------------------------------------
  Status 200: 980 requisições (98.00%)
  Status 404: 15 requisições (1.50%)
  Status 500: 5 requisições (0.50%)
============================================================
```

## Requisitos

- Docker (para execução via container)
- Go 1.21+ (para compilação local)

## Notas Importantes

- Status code 0 indica erro de rede/timeout
- O timeout padrão para cada requisição é de 30 segundos
- A aplicação exibe o progresso em tempo real durante a execução
- Use com responsabilidade e apenas em serviços que você tem autorização para testar

## Licença

MIT
