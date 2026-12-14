package productos

import "testing"

// Comprueba la creación correcta de un producto.
func TestNuevoProducto(t *testing.T) {
	p, err := NuevoProducto(1, "Laptop", 650)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if p.Nombre() != "Laptop" {
		t.Errorf("Nombre incorrecto: %s", p.Nombre())
	}

	if p.Precio() != 650 {
		t.Errorf("Precio incorrecto: %.2f", p.Precio())
	}

	if p.Codigo() != 1 {
		t.Errorf("Código incorrecto: %d", p.Codigo())
	}
}

// Comprueba que no se acepten códigos inválidos.
func TestCodigoInvalido(t *testing.T) {
	_, err := NuevoProducto(0, "Laptop", 650)

	if err == nil {
		t.Error("Se esperaba un error por código inválido")
	}
}

// Comprueba que no se acepten nombres vacíos.
func TestNombreInvalido(t *testing.T) {
	_, err := NuevoProducto(1, "   ", 650)

	if err == nil {
		t.Error("Se esperaba un error por nombre vacío")
	}
}

// Comprueba que no se acepten precios inválidos.
func TestPrecioInvalido(t *testing.T) {
	for _, precio := range []float64{0, -50} {
		_, err := NuevoProducto(1, "Laptop", precio)

		if err == nil {
			t.Errorf("Se esperaba un error para el precio %.2f", precio)
		}
	}
}

// Comprueba que se pueda modificar el precio.
func TestSetPrecio(t *testing.T) {
	p, err := NuevoProducto(1, "Laptop", 650)
	if err != nil {
		t.Fatal(err)
	}

	err = p.SetPrecio(800)

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}

	if p.Precio() != 800 {
		t.Error("El precio no se actualizó")
	}
}

// Comprueba que no se acepten precios inválidos al modificar.
func TestSetPrecioInvalido(t *testing.T) {
	p, _ := NuevoProducto(1, "Laptop", 650)

	for _, precio := range []float64{0, -100} {
		err := p.SetPrecio(precio)

		if err == nil {
			t.Errorf("Se esperaba un error para el precio %.2f", precio)
		}
	}

	if p.Precio() != 650 {
		t.Error("El precio original no debería modificarse")
	}
}

// Comprueba que se pueda modificar el nombre.
func TestSetNombre(t *testing.T) {
	p, _ := NuevoProducto(1, "Laptop", 650)

	err := p.SetNombre("Laptop Gamer")

	if err != nil {
		t.Fatal(err)
	}

	if p.Nombre() != "Laptop Gamer" {
		t.Error("El nombre no se actualizó")
	}
}

// Comprueba que no se permita un nombre vacío al modificar.
func TestSetNombreInvalido(t *testing.T) {
	p, _ := NuevoProducto(1, "Laptop", 650)

	err := p.SetNombre("   ")

	if err == nil {
		t.Error("Se esperaba un error por nombre vacío")
	}

	if p.Nombre() != "Laptop" {
		t.Error("El nombre original no debería modificarse")
	}
}

// Comprueba la búsqueda de productos en el catálogo.
func TestObtenerProducto(t *testing.T) {
	p, err := ObtenerProducto(1)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if p.Nombre() != "Laptop" {
		t.Errorf("Se esperaba Laptop, se obtuvo %s", p.Nombre())
	}
}

// Comprueba que se gestione un producto inexistente.
func TestProductoInexistente(t *testing.T) {
	_, err := ObtenerProducto(999)

	if err == nil {
		t.Error("Se esperaba un error por producto inexistente")
	}
}

// Comprueba la validación de existencia de productos.
func TestProductoValido(t *testing.T) {
	if !ProductoValido(1) {
		t.Error("El producto 1 debería existir")
	}

	if ProductoValido(999) {
		t.Error("El producto 999 no debería existir")
	}
}
