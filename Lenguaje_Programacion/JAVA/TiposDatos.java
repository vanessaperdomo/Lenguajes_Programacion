package JAVA;

public class TiposDatos {

    // Numericos 
    static int edad = 25;
    static double precio = 19.99;
    static int cantidad = 100;
    static double temperatura = -5.5;
    static double altura = 1.75;

    // Texto (String) 
    static String nombre = "Carlos";
    static String mensaje = "Bienvenido a Java";
    static String pais = "Mexico";
    static String ciudad1 = "Bogota";
    static String saludo = "Hola mundo";

    // Booleanos 
    static boolean activo = true;
    static boolean aprobado = false;
    static boolean encendido = true;
    static boolean disponible = false;
    static boolean visible = true;

    // Json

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

    // Binarios 
    
    static byte[] datos = {10, 20, 30};
    static byte[] imagen = new byte[1024];
    static byte[] clave = "secreto".getBytes();
    static byte[] binario = {0, 1, 0, 1};
    static byte[] buffer = new byte[16];
}


