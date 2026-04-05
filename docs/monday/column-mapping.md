# Mapeamento de colunas para o TUI

O `lazy-monday` lê `column_values` de forma genérica e tenta extrair os dados visuais principais.

## Colunas observadas no MVP

| Tipo | Uso no TUI | Observação |
|---|---|---|
| `people` | responsável / assigned to me | pode ter `id` variável por board |
| `status` | coluna `STATUS` | normalmente aparece como texto simples |
| `tags` | coluna `TAGS` | usado também na busca local |
| `time_tracking` | coluna `TEMPO` | somente leitura para timer via API |
| `numbers` / campos customizados | `EST.` | tentativa de reaproveitar estimativa quando existir |

## Regras práticas do app
- `Status()` → pega a primeira coluna do tipo `status`
- `Assignees()` → pega a primeira coluna do tipo `people`/`person`
- `Tags()` → pega a primeira coluna do tipo `tags`
- `TrackedTime()` → pega a primeira coluna `time_tracking`
- `Estimate()` → tenta reutilizar campos com `est`, `estim` ou `numbers`

## Observação importante
Os IDs das colunas não são totalmente padronizados entre boards.
Por isso, o app não deve assumir que sempre existirão colunas chamadas exatamente:
- `people`
- `status`
- `tags`
- `time_tracking`

A estratégia recomendada é preferir o `type` da coluna e usar o `id` real somente quando necessário para filtros/mutations.
