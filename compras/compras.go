package compras

import (
	"errors"
	"fmt"
)

// CalculadorImpuesto define el comportamiento de cualquier
// tipo que pueda calcular un impuesto.
type CalculadorImpuesto interface {
	Calcular(subtotal float64) (float64, error)
}

// IVA representa el impuesto del 15 % utilizado en GoShop.
type IVA struct {
	porcentaje float64
}

// NuevoIVA es el constructor del impuesto.
func NuevoIVA(porcentaje float64) (*IVA, error) {

	if porcentaje < 0 || porcentaje > 100 {
		return nil, errors.New("el porcentaje debe estar entre 0 y 100")
	}

	return &IVA{
		porcentaje: porcentaje,
	}, nil
}

// Calcular implementa la interfaz CalculadorImpuesto.
func (i *IVA) Calcular(subtotal float64) (float64, error) {

	if subtotal < 0 {
		return 0, errors.New("el subtotal no puede ser negativo")
	}

	return subtotal * (i.porcentaje / 100), nil
}

// ImpuestoExento representa una compra sin impuesto.
type ImpuestoExento struct{}

// Calcular también implementa CalculadorImpuesto.
func (e *ImpuestoExento) Calcular(subtotal float64) (float64, error) {

	if subtotal < 0 {
		return 0, errors.New("el subtotal no puede ser negativo")
	}

	return 0, nil
}

// CalcularImpuesto recibe cualquier objeto que implemente
// la interfaz CalculadorImpuesto.
func CalcularImpuesto(c CalculadorImpuesto, subtotal float64) (float64, error) {

	if c == nil {
		return 0, errors.New("el calculador de impuesto no puede ser nulo")
	}

	return c.Calcular(subtotal)
}

// Funciones anteriores conservadas para mantener compatibilidad.
func CalcularIVA(subtotal float64) float64 {
	impuesto, err := NuevoIVA(15)
	if err != nil {
		return 0
	}

	resultado, err := CalcularImpuesto(impuesto, subtotal)
	if err != nil {
		return 0
	}

	return resultado
}

func CalcularTotal(subtotal, iva float64) float64 {
	return subtotal + iva
}

func MostrarResumen(subtotal, iva, total float64) {
	fmt.Println("\n===== RESUMEN DE COMPRA =====")
	fmt.Printf("Subtotal: $%.2f\n", subtotal)
	fmt.Printf("IVA:      $%.2f\n", iva)
	fmt.Printf("TOTAL:    $%.2f\n", total)
	fmt.Println("=============================")
}
