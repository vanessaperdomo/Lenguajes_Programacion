
class FuncionesEjemplo
{
    public int Sumar(int a, int b) {
        return a + b;
    }

    public void Saludar() {
        Console.WriteLine("¡Hola Mundo!");
    }

    public bool EsPar(int num) {
        return num % 2 == 0;
    }

    public int Multiplicar(int a = 1, int b = 1) {
        return a * b;
    }

    public string Mensaje(string nombre) {
        return "Hola " + nombre;
    }
}
