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
    Color  string
}

func (c *Coche) MostrarInfo() {
    fmt.Println("Coche:", c.Marca, c.Modelo, "Color:", c.Color)
}

// 3. Libro
type Libro struct {
    Titulo    string
    Autor     string
    Editorial string
}

func (l *Libro) MostrarDetalles() {
    fmt.Println("Libro:", l.Titulo, "- Autor:", l.Autor, "Editorial:", l.Editorial)
}

// 4. Producto
type Producto struct {
    Nombre    string
    Precio    float64
    Categoria string
}

func (p *Producto) MostrarProducto() {
    fmt.Println("Producto:", p.Nombre, "Precio:", p.Precio, "Categoría:", p.Categoria)
}

// 5. Animal
type Animal struct {
    Especie string
    Patas   int
    Color   string
}

func (a *Animal) MostrarAnimal() {
    fmt.Println("Animal:", a.Especie, "Patas:", a.Patas, "Color:", a.Color)
}

func main() {
    // Crear objetos y llamar metodos
    persona := Persona{Nombre: "Lucía", Edad: 25, Ciudad: "Bogotá"}
    persona.Presentarse()

    coche := Coche{Marca: "Toyota", Modelo: "Corolla", Color: "Rojo"}
    coche.MostrarInfo()

    libro := Libro{Titulo: "Go Básico", Autor: "Juan Pérez", Editorial: "Editorial X"}
    libro.MostrarDetalles()

    producto := Producto{Nombre: "Laptop", Precio: 1500, Categoria: "Electrónica"}
    producto.MostrarProducto()

    animal := Animal{Especie: "Perro", Patas: 4, Color: "Marrón"}
    animal.MostrarAnimal()
}
