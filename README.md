# Rate Limiter em Go

Rate limiter que funciona como **middleware** de um servidor web, limitando requisições
por **IP** ou por **Token de acesso** (header `API_KEY`), com persistência em **Redis**.

A lógica de negócio do limiter é totalmente separada da camada HTTP, e a persistência usa
o **padrão Strategy** — o Redis pode ser trocado por outra implementação apenas mudando a
configuração, sem tocar na regra de negócio.

## Como funciona

- **Limitação por IP:** máximo de requisições por janela de tempo a partir de um mesmo IP.
- **Limitação por Token:** máximo por janela para um token enviado no header `API_KEY`.
- **Precedência (Regra de Ouro):** um token configurado **sobrepõe** o limite de IP.
  Ex.: IP = 10 req/s, token `abc123` = 100 req/s → o token vale 100 req/s.
- **Bloqueio:** ao exceder o limite, o IP/token fica bloqueado por um tempo configurável
  (ex.: 5 min). Durante o bloqueio toda requisição recebe `429`.
- **Resposta de bloqueio:** HTTP `429` com o corpo exato:

  ```
  you have reached the maximum number of requests or actions allowed within a certain time frame
  ```

O algoritmo de contagem é **fixed window** (`INCR` + `EXPIRE` no Redis): o contador da
chave é incrementado a cada requisição e expira automaticamente ao fim da janela.

## Arquitetura

```
cmd/server/main.go            Composição (config → storage → limiter → middleware → server)
configs/                      Carregamento de configuração via env/.env
internal/
├── limiter/                  LÓGICA DE NEGÓCIO (não conhece HTTP)
│   ├── limiter.go            Allow(): precedência, contagem, bloqueio
│   └── storage.go            Interface Storage (a "porta") + LimitConfig + Decision
├── storage/                  IMPLEMENTAÇÕES da persistência (padrão Strategy)
│   ├── redis.go              RedisStorage  (obrigatória)
│   ├── memory.go             MemoryStorage (troca em memória, sem Redis)
│   └── factory.go            New(cfg): escolhe a implementação pela env STORAGE
├── middleware/               LÓGICA HTTP (extrai IP + API_KEY, responde 429)
│   └── rate_limiter.go
└── infra/web/webserver/      Servidor HTTP (chi)
```

A separação é o ponto central:

- O **middleware** só cuida de HTTP: lê o IP (e `X-Forwarded-For`) e o header `API_KEY`,
  pergunta ao limiter se pode passar e responde `429` quando bloqueado.
- O **limiter** é HTTP-agnóstico: aplica a regra de precedência e a decisão de
  permitir/bloquear, delegando a persistência à interface `Storage`.

## Configuração

Tudo é configurado por variáveis de ambiente (ou pelo arquivo `.env` na raiz):

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `SERVER_PORT` | `:8080` | Porta do servidor HTTP |
| `STORAGE` | `redis` | Backend de persistência: `redis` ou `memory` |
| `REDIS_ADDR` | `redis:6379` | Endereço do Redis |
| `REDIS_PASSWORD` | (vazio) | Senha do Redis |
| `REDIS_DB` | `0` | Índice do banco Redis |
| `RATE_LIMIT_IP_MAX_REQUESTS` | `10` | Máximo de requisições por IP por janela |
| `RATE_LIMIT_WINDOW` | `1s` | Tamanho da janela de contagem |
| `RATE_LIMIT_BLOCK_DURATION` | `5m` | Tempo de bloqueio após exceder |
| `TOKEN_LIMITS` | (vazio) | Limites por token: `"token:max,token2:max2"` |

`TOKEN_LIMITS` define o máximo por janela de cada token; todos herdam `RATE_LIMIT_WINDOW`
e `RATE_LIMIT_BLOCK_DURATION`. Um token presente no header `API_KEY` mas **não** listado em
`TOKEN_LIMITS` cai na regra de IP.

## Como trocar a estratégia de persistência

A persistência é selecionada pela env `STORAGE`, resolvida em `internal/storage/factory.go`:

- `STORAGE=redis` → usa `RedisStorage` (padrão).
- `STORAGE=memory` → usa `MemoryStorage` (em memória, útil para rodar sem Redis).

Para adicionar um novo backend (ex.: Memcached, Postgres):

1. Crie um tipo em `internal/storage/` que implemente a interface `limiter.Storage`
   (`Increment`, `Block`, `IsBlocked`).
2. Adicione um `case` em `New(cfg)` no `factory.go`.

Nenhuma alteração é necessária no `limiter` nem no `middleware`.

## Como executar com Docker

Pré-requisito: Docker + Docker Compose.

```bash
cp .env.example .env      # cria o .env a partir do exemplo (versionado)
docker compose up --build
```

Isso sobe o **Redis** e a **aplicação** na porta `8080`. As configurações vêm do `.env`
(o `.env` é ignorado pelo Git; use o `.env.example` versionado como base).

Testando:

```bash
# Limitação por IP (padrão: 10 req/s) — dispare várias vezes rápido para ver o 429
curl -i http://localhost:8080/

# Usando um token com limite próprio (precedência sobre o IP)
curl -i -H "API_KEY: abc123" http://localhost:8080/
```

Quando o limite é excedido:

```
HTTP/1.1 429 Too Many Requests
you have reached the maximum number of requests or actions allowed within a certain time frame
```

## Como executar os testes

Com Docker (sem precisar de Go local nem de Redis — os testes de Redis usam `miniredis`).
Usa o estágio `builder` do `Dockerfile`, que contém o Go e o código-fonte:

```bash
docker build --target builder -t rate-limiter-test .
docker run --rm rate-limiter-test go test ./...
```

Localmente (requer Go 1.26+):

```bash
make test        # roda todos os testes
make test-race   # com detector de data race
make cover       # relatório de cobertura
```

Os testes cobrem, entre outros: a regra de **precedência Token > IP**, o bloqueio ao
exceder o limite, o reset da janela, a expiração do bloqueio e a resposta `429` com o
corpo exato.

## Rodando sem Docker (opcional)

```bash
STORAGE=memory make run
# ou apontando para um Redis local:
STORAGE=redis REDIS_ADDR=localhost:6379 make run
```
