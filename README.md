# 🚰 Problema dos Recipientes de Água - AV1 IA

Implementação de algoritmos de busca para resolver o problema clássico dos recipientes de água utilizando Go.

## 📌 Alunos
- Alan de Souza Correia - 06003869
- Eduardo Pablo Aragão Meyer da Silva - 06003231
- Gustavo Rodrigues - 06003617
- João Gabriel Pinho da Cruz - 06003647

## 📋 Descrição do Problema

Dado três recipientes com capacidades de 8L, 5L e 3L:

- **Estado Inicial:** (8, 0, 0) - recipiente de 8L cheio, demais vazios
- **Estado Objetivo:** (7, 1, 0) - 7L no recipiente de 8L, 1L no de 5L, recipiente de 3L vazio

O objetivo é encontrar uma sequência de transferências entre os recipientes que transforme o estado inicial no estado objetivo, mantendo a conservação de água (sempre 8L no total).

## 🎯 Algoritmos Implementados

Este projeto implementa três algoritmos de busca diferentes:

1. **Busca em Profundidade (Depth-First Search)**
   - Explora os nós mais profundos primeiro
   - Usa uma estrutura de dados em fila
   - Mantém um registro de estados explorados para evitar ciclos

2. **Busca A\* (A-Star Search)**
   - Combina custo do caminho (g) com heurística (h)
   - f(n) = g(n) + h(n)
   - Garante encontrar a solução ótima com heurística admissível

3. **Busca de Melhor Escolha (Best-First Search)**
   - Usa apenas a heurística para priorizar nós
   - f(n) = h(n)
   - Expande primeiro os nós que parecem mais promissores

### Heurística Utilizada

A heurística implementada calcula a distância de Manhattan entre o estado atual e o estado objetivo:

```go
h(n) = |A_atual - 7| + |B_atual - 1| + |C_atual - 0|
```

## 🛠️ Tecnologias

- **Go 1.24.2**
- Biblioteca `github.com/jedib0t/go-pretty/v6` para formatação (opcional)

## 📦 Instalação

### Pré-requisitos

- Go 1.24 ou superior instalado

### Passos

1. Clone o repositório:
```bash
git clone <url-do-repositorio>
cd av1-ia
```

2. Instale as dependências:
```bash
go mod download
```

## 🚀 Como Executar

Execute o programa com:

```bash
go run main.go
```

## 📊 Saída Esperada

O programa exibirá:

1. **Informações do Problema**
   - Capacidades dos recipientes
   - Estado inicial e objetivo

2. **Processo de Exploração**
   - Estados sendo explorados pelos algoritmos

3. **Visualização dos Estados**
   - Tabela formatada mostrando cada passo
   - Barras visuais representando quantidade de água
   - Ação realizada em cada passo

4. **Verificação de Conservação**
   - Confirmação de que a água total permanece constante (8L)

Exemplo de saída:
```
================================================================================
🌳 ÁRVORE DE DECISÕES - PROBLEMA DOS RECIPIENTES DE ÁGUA
================================================================================

📋 PROBLEMA:
   • Recipientes: 8L, 5L, 3L
   • Estado inicial: (8, 0, 0)
   • Estado objetivo: (7, 1, 0)

🔍 EXPLORANDO ÁRVORE DE DECISÕES...

✅ OBJETIVO ENCONTRADO no nível X!

📊 VISUALIZAÇÃO DOS ESTADOS
┌──────┬─────────────┬─────────────┬─────────────┬────────────────────────┐
│ Passo│     8L      │     5L      │     3L      │         Ação           │
├──────┼─────────────┼─────────────┼─────────────┼────────────────────────┤
│   0  │ ████████ 8 │ ░░░░░ 0    │ ░░░ 0      │ Estado inicial 🏠      │
│   1  │ █████░░░ 5 │ ███░░ 3    │ ░░░ 0      │ 8L→5L(3L)              │
...
```

## 🏗️ Estrutura do Código

### Tipos Principais

- **`Node`**: Representa um estado do problema
  - `A`, `B`, `C`: Quantidade atual e capacidade de cada recipiente
  - `Depth`: Identificador único do estado
  - `Parent`: Referência ao nó pai
  - `Action`: Descrição da ação que gerou este estado
  - `Level`: Profundidade do nó na árvore

- **`WaterContainersProblem`**: Define o problema
  - `initial`: Nó inicial
  - `goal`: Nó objetivo

### Funções Principais

- `Actions()`: Retorna as ações possíveis de um estado
- `Result()`: Aplica uma ação e retorna o novo estado
- `GoalTest()`: Verifica se um estado é o objetivo
- `PathCost()`: Calcula o custo de um caminho
- `DepthFirstGraphSearch()`: Implementa busca em profundidade
- `AStarSearch()`: Implementa busca A*
- `bestFirstGraphSearch()`: Implementa busca de melhor escolha
- `Heuristic()`: Função heurística para busca informada

### Funções de Visualização

- `PrintSolutionTree()`: Exibe a solução em formato de tabela com barras visuais
- `PrintSolutionPath()`: Exibe o caminho da solução passo a passo
- `createBar()`: Cria representação visual da quantidade de água

## 📝 Observações Importantes

1. **Conservação de Água**: O programa verifica que a soma total de água permanece constante em todos os estados
2. **Prevenção de Ciclos**: Estados já explorados são armazenados para evitar loops infinitos
3. **Visualização Intuitiva**: Barras visuais facilitam o entendimento das transferências

## 🎓 Contexto Acadêmico

Este projeto foi desenvolvido como parte da avaliação AV1 da disciplina de Inteligência Artificial, demonstrando a aplicação de algoritmos de busca em problemas clássicos de IA.

## 📄 Licença

Este é um projeto acadêmico desenvolvido para fins educacionais.

## 👤 Autor

Projeto desenvolvido para a disciplina de Inteligência Artificial

