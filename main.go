package main

import (
	"fmt"
	"math"
	"strings"
)

type Node struct {
	A      []int
	B      []int
	C      []int
	Depth  string
	Parent *Node
	Action string
	Level  int
}

type WaterContainersProblem struct {
	initial Node
	goal    Node
}

func (w *WaterContainersProblem) Actions(initialNode Node) [][]int {
	possibleActions := [][]int{}

	a, b, c := initialNode.A, initialNode.B, initialNode.C

	bucket := [][]int{a, b, c}

	for i := range len(bucket) {
		for j := range len(bucket) {
			if i != j {
				if bucket[i][0] > 0 && bucket[j][0] < bucket[j][1] {
					possibleActions = append(possibleActions, []int{i, j})
				}
			}
		}
	}

	return possibleActions
}

func (w *WaterContainersProblem) Result(initialNode Node, action []int, parent *Node) Node {

	origin, destination := action[0], action[1]

	amounts := []int{initialNode.A[0], initialNode.B[0], initialNode.C[0]}
	capacities := []int{initialNode.A[1], initialNode.B[1], initialNode.C[1]}

	aguaDisponivel := amounts[origin]
	espacoDestino := capacities[destination] - amounts[destination]
	aguaTransferida := math.Min(float64(aguaDisponivel), float64(espacoDestino))

	amounts[origin] -= int(aguaTransferida)
	amounts[destination] += int(aguaTransferida)

	// Criar descrição da ação
	recipientes := []string{"8L", "5L", "3L"}
	actionDesc := fmt.Sprintf("%s→%s(%dL)", recipientes[origin], recipientes[destination], int(aguaTransferida))

	return Node{
		A:      []int{amounts[0], capacities[0]},
		B:      []int{amounts[1], capacities[1]},
		C:      []int{amounts[2], capacities[2]},
		Depth:  fmt.Sprintf("%d%d%d", amounts[0], amounts[1], amounts[2]),
		Parent: parent,
		Action: actionDesc,
		Level:  parent.Level + 1,
	}

}

func (w *WaterContainersProblem) GoalTest(node Node, goalNode Node) bool {
	return node.A[0] == goalNode.A[0] && node.B[0] == goalNode.B[0] && node.C[0] == goalNode.C[0]
}

func (w *WaterContainersProblem) PathCost(node Node, action []int) int {
	return 1
}

func main() {
	node := Node{
		A:      []int{8, 8},
		B:      []int{0, 5},
		C:      []int{0, 3},
		Depth:  "800",
		Parent: nil,
		Action: "INICIAL",
		Level:  0,
	}

	nodeGoal := Node{
		A:     []int{7, 8},
		B:     []int{1, 5},
		C:     []int{0, 3},
		Depth: "710",
	}

	problem := WaterContainersProblem{
		initial: node,
		goal:    nodeGoal,
	}

	fmt.Println("================================================================================")
	fmt.Println("🌳 ÁRVORE DE DECISÕES - PROBLEMA DOS RECIPIENTES DE ÁGUA")
	fmt.Println("================================================================================")
	fmt.Println()
	fmt.Println("📋 PROBLEMA:")
	fmt.Println("   • Recipientes: 8L, 5L, 3L")
	fmt.Println("   • Estado inicial: (8, 0, 0)")
	fmt.Println("   • Estado objetivo: (7, 1, 0)")
	fmt.Println()

	// solution := DepthFirstGraphSearch(problem)

	fmt.Println()
	fmt.Println("================================================================================")
	fmt.Println("🎯 SOLUÇÃO ENCONTRADA!")
	fmt.Println("================================================================================")
	fmt.Println()

	// PrintSolutionPath(solution)
	// PrintSolutionTree(solution)
	PrintSolutionPath(bestFirstGraphSearch(problem, Heuristic, true))

}

func DepthFirstGraphSearch(problem WaterContainersProblem) Node {

	tree := make([]Node, 0)
	tree = append(tree, problem.initial)
	explored := make(map[string]bool)

	fmt.Println("🔍 EXPLORANDO ÁRVORE DE DECISÕES...")
	fmt.Println()

	for i := 0; i < len(tree); i++ {
		currentNode := tree[i]

		// Mostrar estado atual sendo explorado
		if i < 20 { // Limitar saída para os primeiros 20 estados
			indent := strings.Repeat("  ", currentNode.Level)
			fmt.Printf("%sNível %d: (%d,%d,%d)", indent, currentNode.Level,
				currentNode.A[0], currentNode.B[0], currentNode.C[0])
			if currentNode.Action != "INICIAL" {
				fmt.Printf(" ← %s", currentNode.Action)
			}
			fmt.Println()
		}

		actions := problem.Actions(tree[i])
		for j := range len(actions) {
			child := problem.Result(tree[i], actions[j], &tree[i])
			if _, ok := explored[child.Depth]; !ok {
				tree = append(tree, child)
			}
		}

		if problem.GoalTest(tree[i], problem.goal) {
			fmt.Println()
			fmt.Printf("✅ OBJETIVO ENCONTRADO no nível %d!\n", tree[i].Level)
			return tree[i]
		}
		explored[tree[i].Depth] = true
	}

	return Node{}
}

// PrintSolutionPath imprime o caminho da solução
func PrintSolutionPath(solution Node) {
	path := make([]Node, 0)
	current := &solution

	// Construir caminho reverso
	for current != nil {
		path = append([]Node{*current}, path...)
		current = current.Parent
	}

	fmt.Println("📝 CAMINHO DA SOLUÇÃO:")
	fmt.Println()

	for i, node := range path {
		fmt.Printf("Passo %2d: (%d,%d,%d)", i, node.A[0], node.B[0], node.C[0])

		if node.Action == "INICIAL" {
			fmt.Println(" 🏠 Estado inicial")
		} else if i == len(path)-1 {
			fmt.Printf(" 🎯 %s - OBJETIVO!\n", node.Action)
		} else {
			fmt.Printf(" ← %s\n", node.Action)
		}

		if i < len(path)-1 {
			fmt.Println("         │")
		}
	}

	fmt.Println()
	fmt.Printf("✅ Solução encontrada em %d passos!\n", len(path)-1)
	fmt.Println()
}

// PrintSolutionTree imprime a árvore em formato visual
func PrintSolutionTree(solution Node) {
	path := make([]Node, 0)
	current := &solution

	for current != nil {
		path = append([]Node{*current}, path...)
		current = current.Parent
	}

	fmt.Println("================================================================================")
	fmt.Println("📊 VISUALIZAÇÃO DOS ESTADOS")
	fmt.Println("================================================================================")
	fmt.Println()
	fmt.Println("┌──────┬─────────────┬─────────────┬─────────────┬────────────────────────┐")
	fmt.Println("│ Passo│     8L      │     5L      │     3L      │         Ação           │")
	fmt.Println("├──────┼─────────────┼─────────────┼─────────────┼────────────────────────┤")

	for i, node := range path {
		// Barra visual para quantidade de água
		bar8L := createBar(node.A[0], 8)
		bar5L := createBar(node.B[0], 5)
		bar3L := createBar(node.C[0], 3)

		action := node.Action
		if action == "INICIAL" {
			action = "Estado inicial 🏠"
		} else if i == len(path)-1 {
			action = node.Action + " 🎯"
		}

		fmt.Printf("│  %2d  │ %s │ %s │ %s │ %-22s │\n",
			i, bar8L, bar5L, bar3L, action)
	}

	fmt.Println("└──────┴─────────────┴─────────────┴─────────────┴────────────────────────┘")
	fmt.Println()

	// Verificar conservação de água
	fmt.Println("⚖️  CONSERVAÇÃO DE ÁGUA:")
	fmt.Println()
	allValid := true
	for i, node := range path {
		total := node.A[0] + node.B[0] + node.C[0]
		status := "✓"
		if total != 8 {
			status = "✗"
			allValid = false
		}
		fmt.Printf("Passo %2d: %d + %d + %d = %d %s\n",
			i, node.A[0], node.B[0], node.C[0], total, status)
	}

	if allValid {
		fmt.Println()
		fmt.Println("✅ Água total sempre = 8 litros (conservação verificada!)")
	}
	fmt.Println()
}

// createBar cria uma barra visual para representar quantidade de água
func createBar(amount, capacity int) string {
	filled := "█"
	empty := "░"

	bar := ""
	for i := 0; i < amount; i++ {
		bar += filled
	}
	for i := amount; i < capacity; i++ {
		bar += empty
	}

	return fmt.Sprintf("%s %d", bar, amount)
}

func Heuristic(node Node) int {
	return int(math.Abs(float64(node.A[0]-7))) + int(math.Abs(float64(node.B[0]-1))) + int(math.Abs(float64(node.C[0]-0)))
}

// bestFirstGraphSearch implementa a busca de melhor escolha primeiro (Best-First Search) em Go
func bestFirstGraphSearch(problem WaterContainersProblem, f func(Node) int, display bool) Node {
	type PriorityNode struct {
		node Node
		f    int // f = g + h
	}

	// Função para inserir mantendo a fila de prioridade ordenada
	insertOrdered := func(queue []PriorityNode, pn PriorityNode) []PriorityNode {
		inserted := false
		newQueue := make([]PriorityNode, 0, len(queue)+1)
		for _, item := range queue {
			if !inserted && pn.f < item.f {
				newQueue = append(newQueue, pn)
				inserted = true
			}
			newQueue = append(newQueue, item)
			// Se já inseriu, só copia o resto
		}
		if !inserted {
			newQueue = append(newQueue, pn)
		}
		return newQueue
	}

	// Função para encontrar e remover um nó da fila de prioridade
	removeNode := func(queue []PriorityNode, node Node) ([]PriorityNode, bool) {
		for i, item := range queue {
			if item.node.Depth == node.Depth {
				return append(queue[:i], queue[i+1:]...), true
			}
		}
		return queue, false
	}

	initialNode := problem.initial
	frontier := []PriorityNode{{node: initialNode, f: f(initialNode)}}
	explored := make(map[string]bool)
	frontierMap := make(map[string]int) // Para acesso rápido ao f de cada nó

	for len(frontier) > 0 {
		// Pega o nó com menor f
		current := frontier[0]
		frontier = frontier[1:]
		delete(frontierMap, current.node.Depth)

		if problem.GoalTest(current.node, problem.goal) {
			if display {
				fmt.Printf("%d estados foram expandidos e %d estados permanecem na fronteira\n", len(explored), len(frontier))
			}
			return current.node
		}

		explored[current.node.Depth] = true

		actions := problem.Actions(current.node)
		for _, action := range actions {
			child := problem.Result(current.node, action, &current.node)
			_, inExplored := explored[child.Depth]
			_, inFrontier := frontierMap[child.Depth] // front

			if !inExplored && !inFrontier {
				pn := PriorityNode{node: child, f: f(child)}
				frontier = insertOrdered(frontier, pn)
				frontierMap[child.Depth] = pn.f
			} else if inFrontier {
				// Se o novo f é menor, substitui
				if f(child) < frontierMap[child.Depth] {
					frontier, _ = removeNode(frontier, child)
					pn := PriorityNode{node: child, f: f(child)}
					frontier = insertOrdered(frontier, pn)
					frontierMap[child.Depth] = pn.f
				}
			}
		}
	}
	return Node{}
}
