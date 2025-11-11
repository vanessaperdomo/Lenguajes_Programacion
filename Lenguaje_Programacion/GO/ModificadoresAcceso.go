package ejemplos

// ejemplo 1
type Producto struct {
	Nombre string           // En el modificador publico inicia con letra mayuscula
	codigo string           // Minuscula para privado
	_precio int             // Con gion abajo quiere decir que es protegido
}

// ejemplo 2
type Usuario struct {
	Nombre     string
	contrasena string
	_rol       string
}

// ejemplo 3
type Empleado struct {
	Nombre  string
	id      string
	_salario int
}

// ejemplo 4
type Banco struct {
	Nombre   string
	saldo    float64
	_interes float64
}

// ejemplo 5
type Cuenta struct {
	Titular   string
	nroCuenta string
	_tipo     string
}
