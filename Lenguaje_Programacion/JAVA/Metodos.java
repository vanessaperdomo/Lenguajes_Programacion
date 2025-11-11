package JAVA;

// Metodos con parametros 

class Calculadora {
    public int sumar(int a, int b) {
        return a + b;
    }

    public int restar(int a, int b) {
        return a - b;
    }

    public int multiplicar(int a, int b) {
        return a * b;
    }

    public double dividir(double a, double b) {
        return a / b;
    }

    public double potencia(double baseNum, double exponente) {
        return Math.pow(baseNum, exponente);
    }
}

// Metodos sin parametros y con retorno 

class Persona {
    private String nombre = "Lucia";
    private int edad = 25;

    public String obtenerNombre() {
        return nombre;
    }

    public int obtenerEdad() {
        return edad;
    }

    public String obtenerPais() {
        return "Colombia";
    }

    public String obtenerMensaje() {
        return "Hola mundo";
    }

    public boolean obtenerEstado() {
        return true;
    }
}

// Metodos sin parametros y sin retorno 

class Sistema {
    public void saludar() {
        System.out.println("Hola");
    }

    public void iniciar() {
        System.out.println("Iniciando al sistema");
    }

    public void detener() {
        System.out.println("Sistema detenido");
    }

    public void reiniciar() {
        System.out.println("Reiniciando el sistema");
    }

    public void mostrarInfo() {
        System.out.println("Mostrando informacion");
    }
}
