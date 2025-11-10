package ejemplos

// --------- Númericos ---------
var edad int = 25
var precio float64 = 19.99
var cantidad int = 100
var temperatura float64 = -5.5
var altura float64 = 1.75

// --------- Texto (string) ---------
var nombre string = "Carlos"
var mensaje string = "Bienvenido a Go"
var pais string = "México"
var ciudad1 string = "Bogotá"
var saludo string = "¡Hola Mundo!"

// --------- Booleanos ---------
var activo bool = true
var aprobado bool = false
var encendido bool = true
var disponible bool = false
var visible bool = true

// --------- Estructuras (JSON) ---------
type Persona struct {
	Nombre string
	Edad   int
}

type Producto struct {
	ID    int
	Nombre string
	Precio float64
}

type Usuario struct {
	Usuario string
	Activo  bool
}

type Coche struct {
	Marca  string
	Modelo string
}

type Ciudad struct {
	Nombre string
	Pais   string
}

var persona = Persona{Nombre: "Ana", Edad: 28}
var producto = Producto{ID: 1, Nombre: "Laptop", Precio: 1500}
var usuario = Usuario{Usuario: "admin", Activo: true}
var coche = Coche{Marca: "Toyota", Modelo: "Yaris"}
var ciudad = Ciudad{Nombre: "Bogotá", Pais: "Colombia"}

// --------- Binarios ---------
var datos = []byte{10, 20, 30}
var imagen = make([]byte, 1024)
var clave = []byte("secreto")
var binario = []byte{0, 1, 0, 1}
var buffer = make([]byte, 16)
