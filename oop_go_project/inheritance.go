package main

import "fmt"

type Animal struct {
    Name string
}

func (a Animal) Speak() {
    fmt.Println("Животное издает звук")
}

type Dog struct {
    Animal
}

func (d Dog) Speak() {
    fmt.Println(d.Name, "говорит: Гав")
}

func main() {
    dog := Dog{Animal{Name: "Бобик"}}
    dog.Speak()
}
