package JAVA;

// ----------------- Métodos con parámetros -----------------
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

// ----------------- Métodos sin parámetros y con retorno -----------------
class Persona {
    private String nombre = "Lucía";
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
        return "Hola desde un método";
    }

    public boolean obtenerEstado() {
        return true;
    }
}

// ----------------- Métodos sin parámetros y sin retorno -----------------
class Sistema {
    public void saludar() {
        System.out.println("¡Hola!");
    }

    public void iniciar() {
        System.out.println("Iniciando sistema...");
    }

    public void detener() {
        System.out.println("Sistema detenido");
    }

    public void reiniciar() {
        System.out.println("Reiniciando sistema...");
    }

    public void mostrarInfo() {
        System.out.println("Mostrando información...");
    }
}
