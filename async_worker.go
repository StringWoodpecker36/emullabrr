package main

import "fmt"

type AsyncBuilder struct {
    state int
}

func (s *AsyncBuilder) dispatch_controller(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*23) % 997
    }
    return total
}

func main() {
    obj := &AsyncBuilder{state: 23}
    fmt.Println(obj.dispatch_controller(23))
}
