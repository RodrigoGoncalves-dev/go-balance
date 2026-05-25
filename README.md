# go-balancer

Projeto simples de load balancer em Go com 4 servicos backend de exemplo, suporte a Docker Compose e manifests Kubernetes.

## Como funciona

O projeto tem duas aplicacoes Go:

- `app/`: servidor HTTP simples que responde informando a porta da instancia.
- `lb/`: load balancer HTTP que recebe as requisicoes e encaminha para um backend disponivel.

Fluxo resumido:

1. O load balancer sobe na porta definida por `PORT`.
2. Ele le os backends configurados em `SERVER_LIST`.
3. Cada requisicao e enviada para o proximo backend ativo.
4. Se o proxy falhar ao encaminhar para um backend, esse backend sai da lista de ativos.
5. A cada 5 minutos, o healthcheck TCP revalida backends ativos e inativos.
6. Quando um backend volta a responder, ele entra novamente na rotacao.

## Estrutura

```text
.
|-- app/
|   |-- main.go
|   |-- Dockerfile
|   |-- go.mod
|   `-- go.sum
|-- lb/
|   |-- main.go
|   |-- Dockerfile
|   |-- backend/
|   |-- healthcheck/
|   |-- load_balancer/
|   |-- server-pool/
|   |-- go.mod
|   `-- go.sum
|-- k8s/
|   |-- namespace.yml
|   |-- app1.yml
|   |-- app2.yml
|   |-- app3.yml
|   |-- app4.yml
|   |-- lb.yml
|   `-- kustomization.yml
|-- docker-compose.yml
|-- Makefile
|-- .env
`-- README.md
```

## Requisitos

- Go 1.26.1+
- Docker e Docker Compose
- k3d, kubectl e Make, caso queira rodar no Kubernetes local

## Subindo com Docker Compose

A forma mais simples de rodar tudo localmente e pela stack da raiz:

```bash
docker compose up --build
```

Isso sobe:

- `lb` em `http://localhost:3000`
- `app1` em `http://localhost:3001`
- `app2` em `http://localhost:3002`
- `app3` em `http://localhost:3003`
- `app4` em `http://localhost:3004`

Depois acesse:

```text
http://localhost:3000
```

Ao atualizar a pagina algumas vezes, a resposta deve alternar entre as portas dos backends disponiveis.

## Rodando localmente sem Docker

### 1. Suba os backends

Abra terminais separados dentro de `app/` e rode uma instancia por porta:

```bash
SERVER_PORT=3001 go run main.go
SERVER_PORT=3002 go run main.go
SERVER_PORT=3003 go run main.go
SERVER_PORT=3004 go run main.go
```

No Windows PowerShell:

```powershell
$env:SERVER_PORT="3001"; go run main.go
```

### 2. Configure o load balancer

Na raiz do projeto, o arquivo `.env` define:

```env
PORT=3000
SERVER_LIST=http://localhost:3004,http://localhost:3001,http://localhost:3002,http://localhost:3003
```

### 3. Suba o LB

Dentro de `lb/`, defina as variaveis e rode:

```powershell
$env:PORT="3000"
$env:SERVER_LIST="http://localhost:3001,http://localhost:3002,http://localhost:3003,http://localhost:3004"
go run main.go
```

Depois acesse:

```text
http://localhost:3000
```

## Rodando no Kubernetes local

O diretorio `k8s/` contem os manifests para criar:

- namespace `go-balance`
- deployments e services `app1`, `app2`, `app3` e `app4`
- deployment e service `lb`

Com k3d, kubectl e Make instalados, rode:

```bash
make cluster-create
make docker-build
make image-import
make deploy
make status
```

Para expor o load balancer localmente:

```bash
make port-forward
```

Em seguida acesse:

```text
http://localhost:3000
```

Tambem existe um alvo composto:

```bash
make local-up
```

Observacao: os manifests em `k8s/` usam as imagens `go-balance-app:local` e `go-balance-lb:local`, que tambem sao os valores padrao do Makefile.

## Comandos uteis

```bash
make logs-lb
make restart
make status
make cluster-delete
```

## Variaveis de ambiente

### Load balancer

- `PORT`: porta onde o LB escuta.
- `SERVER_LIST`: lista de URLs dos backends separadas por virgula.

Exemplo:

```env
PORT=3000
SERVER_LIST=http://localhost:3001,http://localhost:3002,http://localhost:3003,http://localhost:3004
```

### App

- `SERVER_PORT`: porta da instancia da aplicacao. Se nao for definida, usa `3001`.

Exemplo:

```env
SERVER_PORT=3001
```

## Comportamento atual

- O balanceamento usa uma lista de backends ativos mantida em memoria.
- A escolha do backend segue a rotacao da lista ativa.
- O proxy reverso usa `httputil.NewSingleHostReverseProxy`.
- Falhas no proxy removem o backend da lista ativa.
- O healthcheck valida conectividade TCP com timeout de 2 segundos.
- A verificacao de saude roda a cada 5 minutos.

## Observacoes

- No Docker Compose e no Kubernetes, o LB usa nomes de servico (`app1`, `app2`, etc.) em vez de `localhost`.
- O projeto ainda e experimental e mantem o estado dos backends somente em memoria.
