package JAVA;

// Ejemplo 1: Clase Persona
class Persona {
    String nombre;
    int edad;
}

// Ejemplo 2: Clase Coche
class Coche {
    String marca;
    String modelo;
}

// Ejemplo 3: Clase Libro
class Libro {
    String titulo;
    String autor;
}

// Ejemplo 4: Clase Producto
class Producto {
    String nombre;
    double precio;
}

// Ejemplo 5: Clase Animal
class Animal {
    String especie;
    int patas;
}

// ----------------- Creacion de objetos -----------------
public class Main {
    public static void main(String[] args) {
        Persona persona1 = new Persona();
        persona1.nombre = "Carlos";
        persona1.edad = 30;

        Coche coche1 = new Coche();
        coche1.marca = "Toyota";
        coche1.modelo = "Yaris";

        Libro libro1 = new Libro();
        libro1.titulo = "1984";
        libro1.autor = "George Orwell";

        Producto producto1 = new Producto();
        producto1.nombre = "Laptop";
        producto1.precio = 1500;

        Animal animal1 = new Animal();
        animal1.especie = "Perro";
        animal1.patas = 4;
    }
}
