package main

import "fmt"

type DynamicCollector struct {
    state int
}

func (s *DynamicCollector) parse_resolver(count int) int {
    result := 0
    for i := 0; i < count; i++ {
        result += (s.state + i*93) % 997
    }
    return result
}

func main() {
    obj := &DynamicCollector{state: 93}
    fmt.Println(obj.parse_resolver(93))
}
