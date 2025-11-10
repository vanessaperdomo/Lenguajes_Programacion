using System;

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
    private string nombre = "Lucía";
    private int edad = 25;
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
    public void MostrarInfo() { Console.WriteLine("Nombre: " + NombreSistema + ", Versión: " + Version); }
}

// 4. Clase Banco
class Banco
{
    private double saldo = 1000;
    public string NombreBanco = "MiBanco";

    public void Depositar(double cantidad) 
    { 
        saldo += cantidad;
        Console.WriteLine("Depósito realizado: " + cantidad);
    }

    public void Retirar(double cantidad) 
    { 
        saldo -= cantidad;
        Console.WriteLine("Retiro realizado: " + cantidad);
    }

    public void MostrarSaldo() 
    { 
        Console.WriteLine("Saldo actual: " + saldo); 
    }
}

// 5. Clase Alumno
class Alumno
{
    private string nombre;
    private int edad;
    public string Curso;

    public Alumno(string nombre, int edad, string curso)
    {
        this.nombre = nombre;
        this.edad = edad;
        this.Curso = curso;
    }

    public void Presentarse() { Console.WriteLine("Hola, soy " + nombre); }
    public void CumplirAños() { edad++; Console.WriteLine(nombre + " ahora tiene " + edad + " años"); }
    public string ObtenerNombre() { return nombre; }
}
