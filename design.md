# Documento de Design TUI: lazy-monday (K9s Style)

## 1. Contexto e Filosofia
O `lazy-monday` é uma interface de terminal (TUI) para gestão de atividades e time-tracking.
**Filosofia de Design:** Inspirado diretamente no `K9s`. A interface deve ser composta por um cabeçalho informativo fixo (com estatísticas, atalhos e logo) e uma **Tabela Principal expansível (Tree-Table)** ocupando o restante da tela. O foco é na densidade de informações, navegação rápida via teclado (Vim-style) e expansão de contexto in-place.

## 2. Estrutura Global do Layout

O terminal não terá múltiplos painéis dividindo a tela. O fluxo é baseado em uma única tabela principal com dados hierárquicos.

### Mockup ASCII da Tela Principal

Contexto:   Trabalho          <?> Help        <c> Comment          _                                 _             
Board:      Sprint 42         </> Search      <e> Edit            | |   __ _ ____ _   _     _ __ ___ | |__  _   _ 
Today:      04h 30m           <enter> Track   <d> Delete          | |  / _` |_  /| | | |   | '_ ` _ \| '_ \| | | |
Active:     Escrever tes...   <space> Expand  <q> Quit            | |__| (_| |/ / | |_| |  | | | | | | | | | |_| |
                                                                  |____|\__,_/___| \__, |  |_| |_| |_|_| |_|\__, |
/buscar: api_                                                                      |___/                    |___/ 

╭─ Items(Sprint 42)[15] ─────────────────────────────────────────────────────────────────────────────────────────╮
│ TIPO  NOME                                       STATUS      TEMPO   EST.  TAGS                     CRIADO HÁ  │
│ ❖ BRD Backend API                                Active      08h15   15h   [api] [backend]          2d         │
│ ▼ ITM   Refatorar auth middleware                In Progress 01h15   04h   [security]               5h         │
│   └─ SUB  Atualizar dependências                 Done        00h30   00h30                          4h         │
│██ └─ SUB  Escrever testes unitários              Tracking    00h45   02h00                          1h        ██│
│ ▶ ITM   Criar rotas de usuário                   Pending     00h00   03h                            1d         │
│ ❖ BRD Frontend Web                               Pending     00h00   20h   [ui] [react]             2d         │
│ ▶ ITM   Ajustar tela de login                    Pending     00h00   05h                            2d         │
│ ❖ BRD Infraestrutura                             Pending     00h00   10h   [devops]                 3d         │
╰────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯

## 3. Especificação dos Componentes Visuais

### 3.1. Cabeçalho (Header)
O cabeçalho não possui bordas e é dividido em três colunas lógicas:
- **Esquerda (Métricas):** Chave em texto padrão, valor com cor de destaque (ex: amarelo ou ciano). Mostra Contexto, Board atual, Tempo total do dia e Tarefa ativa no momento.
- **Centro (Atalhos Básicos):** Formato `<tecla>` (em ciano ou magenta) seguido da ação (em texto branco/cinza).
- **Direita (Logo):** Uma ASCII Art simples para dar identidade à ferramenta, preferencialmente em cor neutra (ex: amarelo escuro ou laranja).

### 3.2. Barra de Busca (Search Prompt)
- Oculta por padrão.
- Quando o usuário pressiona `/`, ela surge logo abaixo do cabeçalho ou no rodapé.
- **Comportamento:** Filtra a tabela principal em tempo real (fuzzy search) buscando por nome da tarefa, tags ou status, revelando pais/filhos correspondentes.

### 3.3. Tabela Principal (Tree-Table)
- **Bordas:** Ocupa toda a largura do terminal. Borda fina com cor correspondente ao status da visualização (ex: ciano quando navegando normalmente, verde quando buscando).
- **Colunas Alinhadas:** `TIPO`, `NOME`, `STATUS`, `TEMPO`, `ESTIMATE`, `TAGS`, `CRIADO HÁ`.
- **Hierarquia Visual (Indentação):**
  - **Boards/Projetos:** Sem indentação. Prefixo `❖`.
  - **Itens (Tarefas):** Indentados com 2 espaços. Prefixo `▶` (colapsado) ou `▼` (expandido).
  - **Sub-itens:** Indentados com 4 espaços. Prefixo `└─`.
- **Destaque de Seleção (Active Row):** A linha onde o cursor está posicionado deve ter o fundo invertido (Background Color) para destacar toda a extensão da tabela, com o texto em cor contrastante (ex: Fundo Ciano, Texto Preto).

## 4. Comportamento e Interação (Instruções para o Copilot)

Ao gerar a lógica desta interface, implemente os seguintes atalhos e comportamentos de teclado:

### Navegação de Tabela
- `j` ou `Seta Baixo`: Move o cursor uma linha para baixo.
- `k` ou `Seta Cima`: Move o cursor uma linha para cima.
- `g` / `G`: Ir para o início / fim da lista.

### Ações Principais
- `Space`: Alterna a expansão (Collapse/Expand) do item atualmente selecionado. Se for um Board, mostra Itens. Se for um Item, mostra Sub-itens. Se já estiver aberto, recolhe.
- `Enter`: Ação principal. Se estiver sobre um Item/Sub-item, inicia ou pausa o contador de tempo (Tracking). Muda o status para "Tracking" ou "Paused".
- `/`: Entra no "Modo de Busca". A tabela passa a filtrar em tempo real os itens que dão "match" com o texto digitado. `Esc` limpa a busca e sai do modo.
- `Esc`: Volta um nível de visualização ou cancela a busca/modo de edição.

### Ações de CRUD & Gestão
- `c`: Abre um prompt rápido (na mesma linha de busca) para adicionar um Comentário ao item selecionado.
- `e`: Abre o modo de edição para alterar o nome/estimativa do item.
- `d`: Remove o item atual (com prompt de confirmação `Y/N`).
- `a`: Adiciona um novo Item (se focado num Board) ou Sub-item (se focado num Item).

## 5. Recomendações de Biblioteca e Implementação
- **Para Golang:** Utilize `bubbletea` para o loop principal, `lipgloss` para estilização e cores, e a biblioteca `bubbles/table` (customizada para suportar indentação) ou componentes de lista.
- **Para Rust:** Utilize `ratatui`. O componente `Table` combinado com um `ListState` é perfeito para renderizar o destaque de linha inteira e a formatação de colunas.