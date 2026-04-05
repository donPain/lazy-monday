# Limitações e cuidados com a API do Monday

## 1) `time_tracking` pode variar por conta/plano/API
Na prática, o `lazy-monday` agora **tenta escrever** na coluna nativa de `time_tracking` usando:
- `change_column_value`
- fallback para `change_multiple_column_values`

Mas o comportamento pode variar conforme:
- permissões do token
- tipo do board/coluna
- restrições da conta do Monday
- versão da API aceita pela conta

### Impacto no `lazy-monday`
O fluxo de apontamento implementado no TUI usa uma abordagem híbrida:
- salva o apontamento manual localmente no SQLite (`time_entries`)
- tenta sincronizar o total na coluna nativa `time_tracking`
- verifica a leitura do item novamente para confirmar o total salvo
- se o Monday rejeitar, mantém o dado local e mostra o erro no painel

Atalho atual:
- `P` no item abre o formulário de apontamento manual
- `Tab` troca entre `dia`, `início` e `fim`
- `Enter` salva
- `d` apaga o apontamento selecionado
- `Esc` fecha o painel

---

## 2) Filtro por responsável depende da coluna correta
O operador `assigned_to_me` funciona no `items_page`, mas precisa do `column_id` real da coluna de pessoas do board.

Exemplo:
```graphql
rules: [{
  column_id: "people_column_id_real"
  compare_value: ["assigned_to_me"]
  operator: any_of
}]
```

---

## 3) Boards grandes precisam de paginação
Se o board tiver muitos itens, usar:
- `items_page` com `limit`
- `next_items_page` com `cursor`

---

## 4) Busca local x busca remota
Estratégia recomendada:
- filtro remoto por responsável no carregamento inicial
- busca local/fuzzy no TUI após os dados chegarem

Isso reduz chamadas à API e deixa a navegação mais rápida.

---

## 5) Scopes que podem ser necessários
Dependendo do token e do fluxo, os seguintes escopos podem ser relevantes:
- `me:read`
- `boards:read`
- `updates:read`
- `updates:write`
- `boards:write`
