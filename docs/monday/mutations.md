# Mutations planejadas para o `lazy-monday`

## 1) Criar comentário / update
```graphql
mutation {
  create_update(
    item_id: 9876543210
    body: "Comentário enviado pelo lazy-monday"
  ) {
    id
  }
}
```

Uso previsto:
- tecla `c` no item selecionado

---

## 2) Criar item
```graphql
mutation {
  create_item(
    board_id: 1234567890
    item_name: "Nova atividade"
  ) {
    id
    name
  }
}
```

Uso previsto:
- tecla `a` quando o foco estiver no board/grupo

---

## 3) Criar subitem
```graphql
mutation {
  create_subitem(
    parent_item_id: 1234567890
    item_name: "Nova subatividade"
  ) {
    id
    name
  }
}
```

Uso previsto:
- tecla `a` quando o foco estiver num item pai

---

## 4) Alterar valores de colunas
Para status, pessoas e outros campos, usar preferencialmente:
- `change_simple_column_value`
- `change_multiple_column_values`

Exemplo de status:
```graphql
mutation {
  change_simple_column_value(
    item_id: 9876543210
    board_id: 1234567890
    column_id: "status"
    value: "Done"
  ) {
    id
  }
}
```

> Antes de automatizar isso no TUI, é importante descobrir o `column_id` real do board.
