package carrito

import (
	"GoShop/productos"
	"testing"
)

// Comprueba que se pueda agregar un producto.
func TestAgregarProducto(t *testing.T) {

	c := NuevoCarrito()

	p, err := productos.NuevoProducto(1, "Laptop", 650)

	if err != nil {
		t.Fatal(err)
	}

	err = c.AgregarProducto(p, 2)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if c.ObtenerCantidad() != 1 {
		t.Error("El carrito debería tener un artículo")
	}
}

// Comprueba el cálculo del subtotal.
func TestCalcularSubtotal(t *testing.T) {

	c := NuevoCarrito()

	p, _ := productos.NuevoProducto(1, "Laptop", 650)

	err := c.AgregarProducto(p, 2)

	if err != nil {
		t.Fatal(err)
	}

	resultado := c.CalcularSubtotal()

	if resultado != 1300 {
		t.Errorf("Se esperaba 1300, se obtuvo %.2f", resultado)
	}
}

// Comprueba que no se acepten cantidades inválidas.
func TestCantidadInvalida(t *testing.T) {

	c := NuevoCarrito()

	p, _ := productos.NuevoProducto(1, "Laptop", 650)

	err := c.AgregarProducto(p, 0)

	if err == nil {
		t.Error("Se esperaba un error por cantidad inválida")
	}
}

// Comprueba que no se acepten productos nulos.
func TestProductoNulo(t *testing.T) {

	c := NuevoCarrito()

	err := c.AgregarProducto(nil, 1)

	if err == nil {
		t.Error("Se esperaba un error por producto nulo")
	}
}
