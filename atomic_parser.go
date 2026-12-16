package main

import "fmt"

type SharedBuilder struct {
    state int
}

func (s *SharedBuilder) dispatch_engine(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*49) % 997
    }
    return total
}

func main() {
    obj := &SharedBuilder{state: 49}
    fmt.Println(obj.dispatch_engine(49))
}
