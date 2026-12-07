package compras

import "testing"

// Prueba del cálculo del IVA del 15 %.
func TestCalcularIVA(t *testing.T) {

	iva, err := NuevoIVA(15)

	if err != nil {
		t.Fatal(err)
	}

	var calculador CalculadorImpuesto = iva

	resultado, err := CalcularImpuesto(calculador, 100)

	if err != nil {
		t.Fatal(err)
	}

	if resultado != 15 {
		t.Errorf("Se esperaba 15, se obtuvo %.2f", resultado)
	}
}

// Prueba del impuesto exento.
func TestImpuestoExento(t *testing.T) {

	var calculador CalculadorImpuesto = &ImpuestoExento{}

	resultado, err := CalcularImpuesto(calculador, 100)

	if err != nil {
		t.Fatal(err)
	}

	if resultado != 0 {
		t.Errorf("Se esperaba 0, se obtuvo %.2f", resultado)
	}
}

// Prueba del rechazo de subtotales negativos.
func TestSubtotalNegativo(t *testing.T) {

	iva, _ := NuevoIVA(15)

	_, err := iva.Calcular(-100)

	if err == nil {
		t.Error("Se esperaba un error por subtotal negativo")
	}
}
