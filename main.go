package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"GoShop/carrito"
	"GoShop/compras"
	"GoShop/httpclient"
	jsonData "GoShop/json"
	"GoShop/productos"
	"GoShop/rest"
)

// leerEntero solicita un número entero y valida la entrada.
func leerEntero(scanner *bufio.Scanner, mensaje string) (int, error) {
	fmt.Print(mensaje)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return 0, err
		}
		return 0, io.EOF
	}

	numero, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		return 0, fmt.Errorf("debe ingresar un número entero")
	}

	return numero, nil
}

// leerTexto solicita una entrada de texto.
func leerTexto(scanner *bufio.Scanner, mensaje string) (string, error) {
	fmt.Print(mensaje)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}

	return strings.TrimSpace(scanner.Text()), nil
}

// mostrarMenu presenta las opciones principales del sistema.
func mostrarMenu() {
	fmt.Println("\n==========================")
	fmt.Println("       BIENVENIDO A")
	fmt.Println("          GOSHOP")
	fmt.Println("==========================")
	fmt.Println("1. Ver productos")
	fmt.Println("2. Realizar una compra")
	fmt.Println("3. Guardar y leer datos JSON")
	fmt.Println("4. Salir")
	fmt.Println("5. Consumir servicio web HTTP")
	fmt.Println("6. Iniciar servidor REST")
	fmt.Println("==========================")
}

// realizarCompra gestiona el proceso de compra.
func realizarCompra(scanner *bufio.Scanner) {
	miCarrito := carrito.NuevoCarrito()

	continuar := "s"

	for strings.ToLower(continuar) == "s" {
		productos.MostrarProductos()

		codigo, err := leerEntero(scanner, "\nIngrese el codigo del producto: ")
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		producto, err := productos.ObtenerProducto(codigo)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		var cantidad int

		for {
			cantidad, err = leerEntero(scanner, "Ingrese la cantidad: ")

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			err = miCarrito.AgregarProducto(producto, cantidad)

			if err == nil {
				break
			}

			fmt.Println("Error:", err)
		}

		fmt.Println("\nProducto:", producto.Nombre())
		fmt.Printf("Precio: $%.2f\n", producto.Precio())
		fmt.Println("Cantidad:", cantidad)
		fmt.Printf("Subtotal: $%.2f\n",
			producto.Precio()*float64(cantidad))

		continuar, err = leerTexto(scanner, "\nDesea agregar otro producto? (s/n): ")
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		if strings.ToLower(continuar) != "s" &&
			strings.ToLower(continuar) != "n" {
			fmt.Println("Opción no válida. Finalizando selección.")
			break
		}
	}

	if miCarrito.ObtenerCantidad() == 0 {
		fmt.Println("No se agregaron productos.")
		return
	}

	subtotal := miCarrito.CalcularSubtotal()

	fmt.Println("\n===== TIPO DE IMPUESTO =====")
	fmt.Println("1. IVA del 15 %")
	fmt.Println("2. Compra exenta de IVA")

	opcionImpuesto, err := leerEntero(scanner, "Seleccione el impuesto: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Utilización de una interfaz para aplicar polimorfismo.
	var calculador compras.CalculadorImpuesto

	switch opcionImpuesto {
	case 1:
		ivaCalculado, err := compras.NuevoIVA(15)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		calculador = ivaCalculado

	case 2:
		calculador = &compras.ImpuestoExento{}

	default:
		fmt.Println("Tipo de impuesto no válido.")
		return
	}

	iva, err := compras.CalcularImpuesto(calculador, subtotal)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	total := compras.CalcularTotal(subtotal, iva)

	compras.MostrarResumen(subtotal, iva, total)
}

// ejecutarJSON gestiona el almacenamiento y lectura de datos JSON.
func ejecutarJSON() {
	jsonData.EjecutarJSON()

	if err := jsonData.GuardarJSON(); err != nil {
		fmt.Println("Error al guardar JSON:", err)
		return
	}

	fmt.Println("Producto guardado correctamente.")

	if err := jsonData.LeerJSON(); err != nil {
		fmt.Println("Error al leer JSON:", err)
		return
	}
}

// main inicia el sistema GoShop.
func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		mostrarMenu()

		opcion, err := leerEntero(scanner, "Seleccione una opcion: ")
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nEntrada finalizada.")
				return
			}

			fmt.Println("Error:", err)
			continue
		}

		switch opcion {
		case 1:
			productos.MostrarProductos()

		case 2:
			realizarCompra(scanner)

		case 3:
			ejecutarJSON()

		case 4:
			fmt.Println("Gracias por utilizar GoShop.")
			return

		case 5:
			httpclient.EjecutarClienteHTTP()

		case 6:
			fmt.Println("Iniciando servidor REST...")
			rest.IniciarServidor()

		default:
			fmt.Println("Opción no válida. Seleccione una opción del 1 al 6.")
		}
	}
}
