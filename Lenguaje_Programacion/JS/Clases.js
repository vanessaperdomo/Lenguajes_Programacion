// 1. Clase Persona
class Persona {
  constructor(nombre, edad) {
    this.nombre = nombre;
    this.edad = edad;
  }

  presentarse() {
    console.log(`Hola, soy ${this.nombre} y tengo ${this.edad} años.`);
  }
}

// 2. Clase Coche
class Coche {
  constructor(marca, modelo) {
    this.marca = marca;
    this.modelo = modelo;
  }

  mostrarInfo() {
    console.log(`Coche: ${this.marca} ${this.modelo}`);
  }
}

// 3. Clase Libro
class Libro {
  constructor(titulo, autor) {
    this.titulo = titulo;
    this.autor = autor;
  }

  mostrarDetalles() {
    console.log(`Libro: ${this.titulo} - Autor: ${this.autor}`);
  }
}

// 4. Clase Producto
class Producto {
  constructor(nombre, precio) {
    this.nombre = nombre;
    this.precio = precio;
  }

  mostrarProducto() {
    console.log(`Producto: ${this.nombre}, Precio: $${this.precio}`);
  }
}

// 5. Clase Animal
class Animal {
  constructor(especie, patas) {
    this.especie = especie;
    this.patas = patas;
  }

  mostrarAnimal() {
    console.log(`Animal: ${this.especie}, Patas: ${this.patas}`);
  }
}
