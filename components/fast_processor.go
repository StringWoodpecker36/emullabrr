package main

import "fmt"

type HybridRouter struct {
    state int
}

func (s *HybridRouter) fetch_adapter(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*19) % 997
    }
    return value
}

func main() {
    obj := &HybridRouter{state: 19}
    fmt.Println(obj.fetch_adapter(19))
}
