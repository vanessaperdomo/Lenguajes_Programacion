// Metodos con parametros

class Calculadora {
  sumar(a, b) { return a + b; }
  restar(a, b) { return a - b; }
  multiplicar(a, b) { return a * b; }
  dividir(a, b) { return a / b; }
  potencia(base, exponente) { return base ** exponente; }
}

//  Metodos sin parametros y con retorno

class Persona {
  constructor() {
    this.nombre = "Lucía";
    this.edad = 25;
  }

  obtenerNombre() { return this.nombre; }
  obtenerEdad() { return this.edad; }
  obtenerPais() { return "Colombia"; }
  obtenerMensaje() { return "Hola desde un método"; }
  obtenerEstado() { return true; }
}

// Metodo sin parámetros y sin retorno

class Sistema {
  saludar() { console.log("¡Hola!"); }
  iniciar() { console.log("Iniciando sistema..."); }
  detener() { console.log("Sistema detenido"); }
  reiniciar() { console.log("Reiniciando sistema..."); }
  mostrarInfo() { console.log("Mostrando información..."); }
}




