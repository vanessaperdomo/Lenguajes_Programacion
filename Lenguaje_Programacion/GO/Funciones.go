package main

import "fmt"

// Suma dos numeros
func sumar(a int, b int) int {
    return a + b
}

// Muestra un saludo
func saludar() {
    fmt.Println("Hola bebe")
}

// Verifica si un numero es par
func esPar(num int) bool {
    return num%2 == 0
}

// Multiplica dos numeros
func multiplicar(a int, b int) int {
    return a * b
}

// Devuelve un mensaje personalizado
func mensaje(nombre string) string {
    return "Hola " + nombre
}
