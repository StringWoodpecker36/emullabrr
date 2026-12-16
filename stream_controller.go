package main

import "fmt"

type SmartGateway struct {
    state int
}

func (s *SmartGateway) collect_context(count int) int {
    result := 0
    for i := 0; i < count; i++ {
        result += (s.state + i*17) % 997
    }
    return result
}

func main() {
    obj := &SmartGateway{state: 17}
    fmt.Println(obj.collect_context(17))
}
