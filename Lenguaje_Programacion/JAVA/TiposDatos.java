package JAVA;

public class TiposDatos {

    // --------- Númericos ---------
    static int edad = 25;
    static double precio = 19.99;
    static int cantidad = 100;
    static double temperatura = -5.5;
    static double altura = 1.75;

    // --------- Texto (String) ---------
    static String nombre = "Carlos";
    static String mensaje = "Bienvenido a Java";
    static String pais = "México";
    static String ciudad1 = "Bogotá";
    static String saludo = "¡Hola Mundo!";

    // --------- Booleanos ---------
    static boolean activo = true;
    static boolean aprobado = false;
    static boolean encendido = true;
    static boolean disponible = false;
    static boolean visible = true;

    // --------- Clases (equivalente a JSON) ---------
    static class Persona {
        String nombre;
        int edad;
    }

    static class Producto {
        int id;
        String nombre;
        double precio;
    }

    static class Usuario {
        String usuario;
        boolean activo;
    }

    static class Coche {
        String marca;
        String modelo;
    }

    static class Ciudad {
        String nombre;
        String pais;
    }

    // --------- Binarios ---------
    static byte[] datos = {10, 20, 30};
    static byte[] imagen = new byte[1024];
    static byte[] clave = "secreto".getBytes();
    static byte[] binario = {0, 1, 0, 1};
    static byte[] buffer = new byte[16];

    public static void main(String[] args) {
        // Crear objetos
        Persona persona = new Persona();
        persona.nombre = "Ana";
        persona.edad = 28;

        Producto producto = new Producto();
        producto.id = 1;
        producto.nombre = "Laptop";
        producto.precio = 1500;

        Usuario usuario = new Usuario();
        usuario.usuario = "admin";
        usuario.activo = true;

        Coche coche = new Coche();
        coche.marca = "Toyota";
        coche.modelo = "Yaris";

        Ciudad ciudad = new Ciudad();
        ciudad.nombre = "Bogotá";
        ciudad.pais = "Colombia";

        // Imprimir ejemplos
        System.out.println("Edad: " + edad);
        System.out.println("Nombre: " + nombre);
        System.out.println("Persona: " + persona.nombre + ", " + persona.edad + " años");
        System.out.println("Producto: " + producto.nombre + ", Precio: " + producto.precio);
        System.out.println("Binario datos[0]: " + datos[0]);
    }
}


