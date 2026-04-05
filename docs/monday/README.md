# Monday API notes for `lazy-monday`

Esta pasta centraliza as anotações práticas da API do Monday usadas pelo projeto.

## Objetivo do MVP
- autenticar via `MONDAY_API_TOKEN`
- descobrir o usuário atual com `me`
- listar boards disponíveis
- carregar itens do **board selecionado**
- filtrar itens **atribuídos ao usuário atual**
- buscar localmente por nome, status, tags e responsável
- preparar mutations para comentário, criação de item e subitem

## Endpoint
- GraphQL endpoint: `https://api.monday.com/v2`
- Header obrigatório:
  - `Authorization: <MONDAY_API_TOKEN>`
  - `Content-Type: application/json`
  - `API-Version: 2023-10`

## Fluxo usado no app
1. `me` → resolve usuário atual
2. `boards` → lista os boards disponíveis
3. `boards(ids: ...) { columns { ... } }` → detecta a coluna de pessoas do board
4. `groups.items_page(...)` → carrega itens do board e tenta filtrar `assigned_to_me`
5. busca local no TUI via `/`

## Arquivos do projeto relacionados
- `internal/api/client.go`
- `internal/model/domain.go`
- `internal/tui/views/items/view.go`
- `internal/tui/components/header.go`

## Próximos passos planejados
- `create_update` para comentários
- `create_item` e `create_subitem`
- expand/collapse real de subitens na árvore
- paginação com `next_items_page`
