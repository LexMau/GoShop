package productos

import "testing"

func TestNuevoProducto(t *testing.T) {

	p, err := NuevoProducto(1, "Laptop", 650)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if p.Nombre() != "Laptop" {
		t.Errorf("Nombre incorrecto")
	}

	if p.Precio() != 650 {
		t.Errorf("Precio incorrecto")
	}
}

func TestPrecioInvalido(t *testing.T) {

	_, err := NuevoProducto(1, "Laptop", -50)

	if err == nil {
		t.Error("Se esperaba un error por precio negativo")
	}
}

func TestSetPrecio(t *testing.T) {

	p, _ := NuevoProducto(1, "Laptop", 650)

	err := p.SetPrecio(800)

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}

	if p.Precio() != 800 {
		t.Error("El precio no se actualizó")
	}
}
