package main

import "fmt"

type SimpleCollector struct {
    state int
}

func (s *SimpleCollector) compute_registry(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*62) % 997
    }
    return total
}

func main() {
    obj := &SimpleCollector{state: 62}
    fmt.Println(obj.compute_registry(62))
}
