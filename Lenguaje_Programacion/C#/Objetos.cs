using System;

// Clase Persona
class Persona
{
    public string Nombre;
    public int Edad;
}

// Clase Coche
class Coche
{
    public string Marca;
    public string Modelo;
}

// Clase Libro
class Libro
{
    public string Titulo;
    public string Autor;
}

// Clase Producto
class Producto
{
    public string Nombre;
    public double Precio;
}

// Clase Animal
class Animal
{
    public string Especie;
    public int Patas;
}

// Programa principal
class Program
{
    static void Main()
    {
        // 1. Objeto Persona
        Persona persona1 = new Persona { Nombre = "Natalia", Edad = 25 };

        // 2. Objeto Coche
        Coche coche1 = new Coche { Marca = "Toyota", Modelo = "Corolla" };

        // 3. Objeto Libro
        Libro libro1 = new Libro { Titulo = "C# Basico", Autor = "Juan Perez" };

        // 4. Objeto Producto
        Producto producto1 = new Producto { Nombre = "Asus", Precio = 2000.15 };

        // 5. Objeto Animal
        Animal animal1 = new Animal { Especie = "Perro", Patas = 4 };

        // Mostrar algunos datos
        Console.WriteLine(persona1.Nombre + " tiene " + persona1.Edad + " años.");
        Console.WriteLine("Coche: " + coche1.Marca + " " + coche1.Modelo);
        Console.WriteLine("Libro: " + libro1.Titulo + " - Autor: " + libro1.Autor);
        Console.WriteLine("Producto: " + producto1.Nombre + " $" + producto1.Precio);
        Console.WriteLine("Animal: " + animal1.Especie + " con " + animal1.Patas + " patas");
    }
}
