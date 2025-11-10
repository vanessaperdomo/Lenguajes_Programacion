package ejemplos

type Persona struct {
	Nombre string
	Edad   int
}

type Coche struct {
	Marca string
	Modelo string
}

type Libro struct {
	Titulo string
	Autor  string
}

type Producto struct {
	Nombre string
	Precio float64
}

type Animal struct {
	Especie string
	Patas   int
}

// Ejemplos de objetos
var persona1 = Persona{Nombre: "Carlos", Edad: 30}
var coche1 = Coche{Marca: "Toyota", Modelo: "Yaris"}
var libro1 = Libro{Titulo: "1984", Autor: "George Orwell"}
var producto1 = Producto{Nombre: "Laptop", Precio: 1500}
var animal1 = Animal{Especie: "Perro", Patas: 4}
