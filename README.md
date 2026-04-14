# Soccer Stats

Backend em Go com frontend React para previsão simples de partidas do Campeonato Brasileiro Série A usando a API `football-data.org`.

## Stack

- Go
- React + Vite
- Redis
- Docker

## O que o projeto faz

- consulta partidas de times na API `football-data.org`
- usa cache Redis para reduzir chamadas repetidas
- calcula estatísticas simples dos times
- calcula probabilidade de vitória entre dois times
- exibe o resultado em uma interface web simples

## Estrutura do projeto

```text
.
├── cmd/server
├── internal/cache
├── internal/handlers
├── internal/services
├── frontend
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## Variáveis de ambiente

O projeto usa:

```bash
FOOTBALL_DATA_API_TOKEN=seu_token_aqui
```

## Como rodar com Docker Compose

Crie um arquivo `.env` na raiz:

```bash
FOOTBALL_DATA_API_TOKEN=seu_token_aqui
```

Suba a aplicação:

```bash
docker compose up --build
```

A aplicação ficará disponível em:

```text
http://localhost:8080
```

## Como rodar com o script do projeto

O projeto inclui o script [run-docker.sh](/mnt/d/Vinicius%20-%20projects/Soccer-stats/run-docker.sh) para facilitar a subida dos containers.

Primeiro, dê permissão de execução:

```bash
chmod +x run-docker.sh
```

Subir em produção:

```bash
DEV=false ./run-docker.sh up
```

Subir em desenvolvimento:

```bash
DEV=true ./run-docker.sh up
```

Parar produção:

```bash
DEV=false ./run-docker.sh down
```

Parar desenvolvimento:

```bash
DEV=true ./run-docker.sh down
```

## Como rodar em modo dev

O modo dev sobe um container com Go, Node e Redis interno, monta o código local e ativa logs com a tag `[DEBUG]`.

Crie um `.env`:

```bash
FOOTBALL_DATA_API_TOKEN=seu_token_aqui
DEBUG=true
```

Suba:

```bash
docker compose -f docker-compose.dev.yml up --build
```

Esse modo:

- monta o projeto local em `/app`
- instala dependências do frontend no container
- gera o build do React ao subir
- roda o backend com `go run`
- mostra logs `[DEBUG]` quando `DEBUG=true`

## Como rodar com Docker direto

```bash
docker build -t soccer-stats .
docker run --rm -p 8080:8080 -e FOOTBALL_DATA_API_TOKEN=seu_token_aqui soccer-stats
```

## Endpoints

### `GET /health`

Verifica se a aplicação está no ar e testa o Redis com um `set/get`.

Exemplo de resposta:

```json
{
  "status": "ok",
  "redisValue": "ok"
}
```

### `GET /prediction?teamA={id}&teamB={id}`

Busca as partidas dos dois times, calcula estatísticas e retorna a probabilidade de vitória de cada um.

Exemplo:

```text
GET /prediction?teamA=1777&teamB=1766
```

Exemplo de resposta:

```json
{
  "teamAName": "Palmeiras",
  "teamA": 0.65,
  "teamBName": "Flamengo",
  "teamB": 0.35
}
```

## Logs de debug

Quando `DEBUG=true`, a aplicação passa a emitir logs com a tag `[DEBUG]` para acompanhar:

- requests recebidas
- cache hit/miss no Redis
- chamadas à API externa
- cálculo de estatísticas
- cálculo de previsão
- entrega de arquivos estáticos

Exemplo:

```text
[DEBUG] request GET /prediction?teamA=1777&teamB=1766
[DEBUG] buscando partidas do time teamID=1777
[DEBUG] redis cache miss key=team:1777:matches
```

## Frontend

O frontend é servido pelo próprio backend Go depois do build. Ao acessar `/`, a interface React é carregada e consome o endpoint `/prediction`.

## Regras atuais da previsão

- usa partidas do time na Série A
- calcula forma recente a partir dos resultados retornados
- usa média de gols marcados para ataque
- usa média de gols sofridos para defesa
- aplica pesos simples no cálculo de força

## Observações

- o Redis roda no mesmo container para simplificar os testes
- o projeto está organizado para facilitar evolução futura
- a integração com a API está focada no Brasileirão Série A
- para subir sem erro, `FOOTBALL_DATA_API_TOKEN` precisa estar configurada
