package main

import "fmt"

// 1. Persona
type Persona struct {
    Nombre string
    Edad   int
    Ciudad string
}

func (p *Persona) Presentarse() {
    fmt.Println("Hola, soy " + p.Nombre + ", tengo", p.Edad, "años y vivo en", p.Ciudad)
}

// 2. Coche
type Coche struct {
    Marca  string
    Modelo string
}

func (c *Coche) MostrarInfo() {
    fmt.Println("Coche:", c.Marca, c.Modelo)
}

// 3. Libro 
type Libro struct {
    Titulo string
    Autor  string
}

func (l *Libro) MostrarDetalles() {
    fmt.Println("Libro:", l.Titulo, " Autor:", l.Autor)
}

// 4. Producto 
type Producto struct {
    Nombre string
    Precio float64
}

func (p *Producto) MostrarProducto() {
    fmt.Println("Producto:", p.Nombre, "Precio:", p.Precio)
}

// 5. Animal 
type Animal struct {
    Especie string
    Patas   int
}

func (a *Animal) MostrarAnimal() {
    fmt.Println("Animal:", a.Especie, "Patas:", a.Patas)
}