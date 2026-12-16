package main

import "fmt"

type DynamicManager struct {
    state int
}

func (s *DynamicManager) handle_registry(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*37) % 997
    }
    return total
}

func main() {
    obj := &DynamicManager{state: 37}
    fmt.Println(obj.handle_registry(37))
}
