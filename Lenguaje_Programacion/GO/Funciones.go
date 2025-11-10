package main

import "fmt"

// Suma dos números
func sumar(a int, b int) int {
    return a + b
}

// Muestra un saludo
func saludar() {
    fmt.Println("¡Hola Mundo!")
}

// Verifica si un número es par
func esPar(num int) bool {
    return num%2 == 0
}

// Multiplica dos números
func multiplicar(a int, b int) int {
    return a * b
}

// Devuelve un mensaje personalizado
func mensaje(nombre string) string {
    return "Hola " + nombre
}
