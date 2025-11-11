package main

import (
	"fmt"
	"math"
)

// Metodos con parametros 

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

// Metodos sin parametros y con retorno 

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
	return "Hola mundo"
}

func (p Persona) ObtenerEstado() bool {
	return true
}

// Metodos sin parametros y sin retorno 

type Sistema struct{}

func (s Sistema) Saludar() {
	fmt.Println("Hola, buenos dias")
}

func (s Sistema) Iniciar() {
	fmt.Println("Iniciando al sistema")
}

func (s Sistema) Detener() {
	fmt.Println("Sistema detenido")
}

func (s Sistema) Reiniciar() {
	fmt.Println("Reiniciando el sistema")
}

func (s Sistema) MostrarInfo() {
	fmt.Println("Mostrando informacion")
}


