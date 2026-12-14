package concurrencia

import (
	"testing"
)

// Comprueba que las goroutines finalicen correctamente.
func TestEjecutarEjemplo(t *testing.T) {
	EjecutarEjemplo()
}

// Comprueba que el contador atómico llegue a 10.
func TestEjecutarAtomic(t *testing.T) {
	resultado := EjecutarAtomic()

	if resultado != 10 {
		t.Errorf("Se esperaba 10, pero se obtuvo %d", resultado)
	}
}

// Comprueba que las operaciones atómicas sean consistentes.
func TestEjecutarAtomicRepetido(t *testing.T) {
	for i := 0; i < 100; i++ {
		resultado := EjecutarAtomic()

		if resultado != 10 {
			t.Fatalf("En la ejecución %d se esperaba 10, se obtuvo %d", i+1, resultado)
		}
	}
}

// Comprueba que el ejemplo de canales pueda ejecutarse.
func TestEjecutarCanal(t *testing.T) {
	EjecutarCanal()
}
