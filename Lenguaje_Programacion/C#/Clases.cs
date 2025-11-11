

// 1. Clase Calculadora
class Calculadora
{
    public int Numero1;
    public int Numero2;
    public double Resultado;

    public int Sumar() { return Numero1 + Numero2; }
    public int Restar() { return Numero1 - Numero2; }
    public double Multiplicar() { return Numero1 * Numero2; }
}

// 2. Clase Persona
class Persona
{
    private string nombre = "Danna";
    private int edad = 17;
    private string pais = "Colombia";

    public string ObtenerNombre() { return nombre; }
    public int ObtenerEdad() { return edad; }
    public string ObtenerPais() { return pais; }
}

// 3. Clase Sistema
class Sistema
{
    public string NombreSistema = "Gestor";
    public string Version = "1.0";

    public void Iniciar() { Console.WriteLine("Sistema iniciado"); }
    public void Detener() { Console.WriteLine("Sistema detenido"); }
    public void MostrarInfo() { Console.WriteLine("Nombre: " + NombreSistema + ", Version: " + Version); }
}

// 4. Clase Banco
class Banco
{
    public string NombreBanco = "Bancolombia";
    private double saldo = 1000;

    public void MostrarSaldo() 
    { 
        Console.WriteLine("Banco: " + NombreBanco + ", Saldo: " + saldo); 
    }
}

// 5. Clase Alumno
class Alumno
{
    private string nombre = "Emily";
    private string curso = "Programacion";

    public void Presentarse() 
    { 
        Console.WriteLine("Hola, soy " + nombre + " del curso " + curso); 
    }
}
