package JAVA;

public class FuncionesEjemplo {

    public int sumar(int a, int b) {
        return a + b;
    }

    public void saludar() {
        System.out.println("¡Hola Mundo!");
    }

    public boolean esPar(int num) {
        return num % 2 == 0;
    }

    public int multiplicar(int a, int b) {
        return a * b;
    }

    public String mensaje(String nombre) {
        return "Hola " + nombre;
    }

    public static void main(String[] args) {
        FuncionesEjemplo f = new FuncionesEjemplo();
        System.out.println(f.sumar(5, 3));
        f.saludar();
        System.out.println(f.esPar(10));
        System.out.println(f.multiplicar(4, 5));
        System.out.println(f.mensaje("Laura"));
    }
}

