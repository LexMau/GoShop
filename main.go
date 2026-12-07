package main

import (
	"GoShop/carrito"
	"GoShop/compras"
	"GoShop/productos"
	"fmt"
	"strings"
)

func main() {

	var opcion int

	for {

		fmt.Println("\n==========================")
		fmt.Println("       BIENVENIDO A")
		fmt.Println("          GOSHOP")
		fmt.Println("==========================")
		fmt.Println("1. Ver productos")
		fmt.Println("2. Realizar una compra")
		fmt.Println("3. Salir")
		fmt.Println("==========================")
		fmt.Print("Seleccione una opcion: ")

		fmt.Scan(&opcion)

		switch opcion {

		case 1:
			productos.MostrarProductos()

		case 2:

			// Crear un nuevo objeto Carrito.
			miCarrito := carrito.NuevoCarrito()

			continuar := "s"

			for strings.ToLower(continuar) == "s" {

				productos.MostrarProductos()

				var codigo int
				var cantidad int

				fmt.Print("\nIngrese el codigo del producto: ")
				fmt.Scan(&codigo)

				// Buscar el producto y controlar errores.
				producto, err := productos.ObtenerProducto(codigo)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				// Validar la cantidad.
				for {
					fmt.Print("Ingrese la cantidad: ")
					fmt.Scan(&cantidad)

					err := miCarrito.AgregarProducto(producto, cantidad)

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

				fmt.Print("\nDesea agregar otro producto? (s/n): ")
				fmt.Scan(&continuar)
			}

			// Comprobar que el carrito tenga productos.
			if miCarrito.ObtenerCantidad() > 0 {

				subtotal := miCarrito.CalcularSubtotal()

				// Crear el objeto IVA.

				// Seleccionar el tipo de impuesto.
				fmt.Println("\n===== TIPO DE IMPUESTO =====")
				fmt.Println("1. IVA del 15 %")
				fmt.Println("2. Compra exenta de IVA")
				fmt.Print("Seleccione el impuesto: ")

				var opcionImpuesto int
				fmt.Scan(&opcionImpuesto)

				// Declarar una variable de tipo interfaz.
				var calculador compras.CalculadorImpuesto

				switch opcionImpuesto {

				case 1:
					ivaCalculado, err := compras.NuevoIVA(15)

					if err != nil {
						fmt.Println("Error:", err)
						continue
					}

					calculador = ivaCalculado

				case 2:
					calculador = &compras.ImpuestoExento{}

				default:
					fmt.Println("Tipo de impuesto no válido.")
					continue
				}

				// Calcular el impuesto mediante polimorfismo.
				iva, err := compras.CalcularImpuesto(calculador, subtotal)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				// Calcular el total de la compra.
				total := compras.CalcularTotal(subtotal, iva)

				compras.MostrarResumen(subtotal, iva, total)

				compras.MostrarResumen(subtotal, iva, total)

			} else {
				fmt.Println("No se agregaron productos.")
			}

		case 3:
			fmt.Println("Gracias por utilizar GoShop.")
			return

		default:
			fmt.Println("Opcion no valida. Intente nuevamente.")
		}
	}
}
