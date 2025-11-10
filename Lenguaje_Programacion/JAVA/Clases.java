package JAVA;

// Ejemplo 1: Clase Persona
class Persona {
    String nombre;
    int edad;

    void saludar() {
        System.out.println("Hola, mi nombre es " + nombre + " y tengo " + edad + " años.");
    }
}

// Ejemplo 2: Clase Coche
class Coche {
    String marca;
    String modelo;
    int velocidadMaxima;

    void mostrarInfo() {
        System.out.println("Coche: " + marca + " " + modelo + ", velocidad máxima: " + velocidadMaxima + " km/h");
    }
}

// Ejemplo 3: Clase Libro
class Libro {
    String titulo;
    String autor;
    int paginas;

    void mostrarDetalles() {
        System.out.println(titulo + " de " + autor + ", " + paginas + " páginas.");
    }
}

// Ejemplo 4: Clase Producto
class Producto {
    int id;
    String nombre;
    double precio;

    void mostrarPrecio() {
        System.out.println("El producto " + nombre + " cuesta $" + precio);
    }
}

// Ejemplo 5: Clase Animal
class Animal {
    String especie;
    int patas;
    boolean domesticado;

    void describir() {
        System.out.println("Animal: " + especie + ", patas: " + patas + ", domesticado: " + domesticado);
    }
}

