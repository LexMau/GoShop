package carrito

import (
	"testing"

	"GoShop/productos"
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

	if c.ObtenerItems()[0].ObtenerCantidad() != 2 {
		t.Error("La cantidad del producto debería ser 2")
	}
}

// Comprueba que se acumulen las cantidades del mismo producto.
func TestAgregarProductoRepetido(t *testing.T) {
	c := NuevoCarrito()

	p, err := productos.NuevoProducto(1, "Laptop", 650)
	if err != nil {
		t.Fatal(err)
	}

	if err := c.AgregarProducto(p, 2); err != nil {
		t.Fatal(err)
	}

	if err := c.AgregarProducto(p, 3); err != nil {
		t.Fatal(err)
	}

	if c.ObtenerCantidad() != 1 {
		t.Errorf("Se esperaba 1 artículo, se obtuvieron %d", c.ObtenerCantidad())
	}

	cantidad := c.ObtenerItems()[0].ObtenerCantidad()

	if cantidad != 5 {
		t.Errorf("Se esperaban 5 unidades, se obtuvieron %d", cantidad)
	}
}

// Comprueba el cálculo del subtotal.
func TestCalcularSubtotal(t *testing.T) {
	c := NuevoCarrito()

	p, err := productos.NuevoProducto(1, "Laptop", 650)
	if err != nil {
		t.Fatal(err)
	}

	if err := c.AgregarProducto(p, 2); err != nil {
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

	p, err := productos.NuevoProducto(1, "Laptop", 650)
	if err != nil {
		t.Fatal(err)
	}

	for _, cantidad := range []int{0, -1, -5} {
		err := c.AgregarProducto(p, cantidad)

		if err == nil {
			t.Errorf("Se esperaba un error para la cantidad %d", cantidad)
		}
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

// Comprueba que el carrito inicialmente esté vacío.
func TestNuevoCarritoVacio(t *testing.T) {
	c := NuevoCarrito()

	if c.ObtenerCantidad() != 0 {
		t.Error("El carrito debería iniciar vacío")
	}

	if c.CalcularSubtotal() != 0 {
		t.Error("El subtotal inicial debería ser cero")
	}
}
