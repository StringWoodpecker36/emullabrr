package main

import "fmt"

type CoreManager struct {
    state int
}

func (s *CoreManager) render_cache(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*50) % 997
    }
    return total
}

func main() {
    obj := &CoreManager{state: 50}
    fmt.Println(obj.render_cache(50))
}
