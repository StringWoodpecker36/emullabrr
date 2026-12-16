package main

import "fmt"

type HybridProcessor struct {
    state int
}

func (s *HybridProcessor) build_context(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*55) % 997
    }
    return value
}

func main() {
    obj := &HybridProcessor{state: 55}
    fmt.Println(obj.build_context(55))
}
