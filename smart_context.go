package main

import "fmt"

type BatchAdapter struct {
    state int
}

func (s *BatchAdapter) load_router(count int) int {
    result := 0
    for i := 0; i < count; i++ {
        result += (s.state + i*57) % 997
    }
    return result
}

func main() {
    obj := &BatchAdapter{state: 57}
    fmt.Println(obj.load_router(57))
}
