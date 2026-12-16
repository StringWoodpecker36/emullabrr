package main

import "fmt"

type HybridEngine struct {
    state int
}

func (s *HybridEngine) parse_engine(count int) int {
    result := 0
    for i := 0; i < count; i++ {
        result += (s.state + i*17) % 997
    }
    return result
}

func main() {
    obj := &HybridEngine{state: 17}
    fmt.Println(obj.parse_engine(17))
}
