package main

import "fmt"

type StreamSession struct {
    state int
}

func (s *StreamSession) render_handler(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*9) % 997
    }
    return acc
}

func main() {
    obj := &StreamSession{state: 9}
    fmt.Println(obj.render_handler(9))
}
