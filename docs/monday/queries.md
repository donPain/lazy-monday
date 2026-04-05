# Queries úteis do Monday

## 1) Usuário atual
```graphql
query {
  me {
    id
    name
    email
    title
    url
  }
}
```

Uso no app:
- preencher o cabeçalho
- descobrir o contexto de "assigned to me"

---

## 2) Boards disponíveis
```graphql
query {
  boards(limit: 50) {
    id
    name
    description
    board_kind
  }
}
```

Uso no app:
- tela inicial de navegação de boards

---

## 3) Descobrir a coluna de responsáveis do board
> Nem todo board usa `people` como ID fixo. O mais seguro é detectar a coluna pelo `type`.

```graphql
query ($boardId: [ID!]) {
  boards(ids: $boardId) {
    columns {
      id
      title
      type
    }
  }
}
```

Uso no app:
- localizar a coluna do tipo `people` / `multiple-person`
- montar o filtro `assigned_to_me`

---

## 4) Itens do board atribuídos ao usuário atual
> Para evitar erro de complexidade, o `lazy-monday` usa uma query **leve**, sem expandir subitens no carregamento inicial.

```graphql
query ($boardId: [ID!], $peopleColumnId: ID!, $columnIds: [String!]) {
  boards(ids: $boardId) {
    items_page(
      limit: 25
      query_params: {
        rules: [{
          column_id: $peopleColumnId
          compare_value: ["assigned_to_me"]
          operator: any_of
        }]
        operator: and
      }
    ) {
      items {
        id
        name
        created_at
        updated_at
        group {
          id
          title
          color
        }
        column_values(ids: $columnIds) {
          id
          text
          type
        }
      }
    }
  }
}
```

Uso no app:
- listar as atividades do board selecionado
- focar apenas no que é de responsabilidade do usuário atual
- manter a query abaixo do limite de complexidade da API

---

## 5) Subitens de um item
```graphql
query ($itemId: [ID!]) {
  items(ids: $itemId) {
    subitems {
      id
      name
      created_at
      updated_at
      column_values {
        id
        text
        type
        value
      }
    }
  }
}
```

Uso no app:
- expansão futura do tree-table com `space`

---

## 6) Ler a coluna nativa de time tracking de um item
```graphql
query ($itemId: [ID!]) {
  items(ids: $itemId) {
    id
    board {
      id
    }
    column_values {
      id
      type
      text
      value
    }
  }
}
```

Uso no app:
- detectar a coluna `time_tracking`
- ler `duration` atual em segundos
- calcular o novo total antes de atualizar

---

## 7) Atualizar a coluna de time tracking
Tentativa principal:

```graphql
mutation ($boardId: ID!, $itemId: ID!, $columnId: String!, $value: JSON!) {
  change_column_value(
    board_id: $boardId
    item_id: $itemId
    column_id: $columnId
    value: $value
  ) {
    id
  }
}
```

Fallback usado pelo app:

```graphql
mutation ($boardId: ID!, $itemId: ID!, $columnValues: JSON!) {
  change_multiple_column_values(
    board_id: $boardId
    item_id: $itemId
    column_values: $columnValues
  ) {
    id
  }
}
```

Uso no app:
- sincronizar o total de segundos após `P` salvar um apontamento
- tentar validar o valor retornando uma nova leitura do item
