package main

import "fmt"

type SmartHandler struct {
    state int
}

func (s *SmartHandler) decode_manager(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*93) % 997
    }
    return acc
}

func main() {
    obj := &SmartHandler{state: 93}
    fmt.Println(obj.decode_manager(93))
}
