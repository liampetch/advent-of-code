package aoc

import "container/heap"

type pqItem[T any] struct {
        value    T
        priority int
}

type pqItems[T any] []pqItem[T]

func (q pqItems[T]) Len() int           { return len(q) }
func (q pqItems[T]) Less(i, j int) bool { return q[i].priority < q[j].priority }
func (q pqItems[T]) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pqItems[T]) Push(x any)        { *q = append(*q, x.(pqItem[T])) }
func (q *pqItems[T]) Pop() any {
        old := *q
        last := old[len(old)-1]
        *q = old[:len(old)-1]
        return last
}

// PriorityQueue pops the lowest priority first.
type PriorityQueue[T any] struct{ items pqItems[T] }

func (pq *PriorityQueue[T]) Add(value T, priority int) {
        heap.Push(&pq.items, pqItem[T]{value, priority})
}

func (pq *PriorityQueue[T]) Next() T {
        return heap.Pop(&pq.items).(pqItem[T]).value
}

func (pq *PriorityQueue[T]) Len() int { return len(pq.items) }
