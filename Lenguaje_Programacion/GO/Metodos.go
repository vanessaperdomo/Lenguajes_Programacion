package main

import (
	"fmt"
	"math"
)

// ----------------- Métodos con parámetros -----------------
type Calculadora struct{}

func (c Calculadora) Sumar(a, b int) int {
	return a + b
}

func (c Calculadora) Restar(a, b int) int {
	return a - b
}

func (c Calculadora) Multiplicar(a, b int) int {
	return a * b
}

func (c Calculadora) Dividir(a, b float64) float64 {
	return a / b
}

func (c Calculadora) Potencia(baseNum, exponente float64) float64 {
	return math.Pow(baseNum, exponente)
}

// ----------------- Métodos sin parámetros y con retorno -----------------
type Persona struct {
	nombre string
	edad   int
}

func (p Persona) ObtenerNombre() string {
	return p.nombre
}

func (p Persona) ObtenerEdad() int {
	return p.edad
}

func (p Persona) ObtenerPais() string {
	return "Colombia"
}

func (p Persona) ObtenerMensaje() string {
	return "Hola desde un método"
}

func (p Persona) ObtenerEstado() bool {
	return true
}

// ----------------- Métodos sin parámetros y sin retorno -----------------
type Sistema struct{}

func (s Sistema) Saludar() {
	fmt.Println("¡Hola!")
}

func (s Sistema) Iniciar() {
	fmt.Println("Iniciando sistema...")
}

func (s Sistema) Detener() {
	fmt.Println("Sistema detenido")
}

func (s Sistema) Reiniciar() {
	fmt.Println("Reiniciando sistema...")
}

func (s Sistema) MostrarInfo() {
	fmt.Println("Mostrando información...")
}


