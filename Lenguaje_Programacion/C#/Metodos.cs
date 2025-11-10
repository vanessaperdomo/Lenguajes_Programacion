
// Metodos con parametros
class Calculadora
{
  public int Sumar(int a, int b) { return a + b; }
  public int Restar(int a, int b) { return a - b; }
  public int Multiplicar(int a, int b) { return a * b; }
  public double Dividir(double a, double b) { return a / b; }
  public double Potencia(double baseNum, double exponente) { return Math.Pow(baseNum, exponente); }
}


// Metodos sin parametros y con retorno
class Persona
{
  private string nombre = "Lucía";
  private int edad = 25;

  public string ObtenerNombre() { return nombre; }
  public int ObtenerEdad() { return edad; }
  public string ObtenerPais() { return "Colombia"; }
  public string ObtenerMensaje() { return "Hola desde un método"; }
  public bool ObtenerEstado() { return true; }
}

// Metodos sin parametros y sin retorno

class Sistema
{
    public void Saludar() { Console.WriteLine("¡Hola!"); }
    public void Iniciar() { Console.WriteLine("Iniciando sistema..."); }
    public void Detener() { Console.WriteLine("Sistema detenido"); }
    public void Reiniciar() { Console.WriteLine("Reiniciando sistema..."); }
    public void MostrarInfo() { Console.WriteLine("Mostrando información..."); }
}