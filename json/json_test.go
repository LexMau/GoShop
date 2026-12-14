package json

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Comprueba la conversión de un producto a JSON y viceversa.
func TestConvertirJSON(t *testing.T) {
	producto := Producto{
		Nombre: "Laptop MSI",
		Precio: 810.75,
		Stock:  5,
	}

	datos, err := json.Marshal(producto)
	if err != nil {
		t.Fatalf("Error al convertir JSON: %v", err)
	}

	var resultado Producto

	err = json.Unmarshal(datos, &resultado)
	if err != nil {
		t.Fatalf("Error al recuperar JSON: %v", err)
	}

	if resultado.Nombre != producto.Nombre {
		t.Errorf("El nombre no coincide")
	}

	if resultado.Precio != producto.Precio {
		t.Errorf("El precio no coincide")
	}

	if resultado.Stock != producto.Stock {
		t.Errorf("El stock no coincide")
	}
}

// Comprueba que se pueda guardar y recuperar un producto.
func TestGuardarYLeerJSON(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "productos.json")

	producto := Producto{
		Nombre: "Laptop MSI",
		Precio: 810.75,
		Stock:  5,
	}

	err := GuardarJSONEn(ruta, producto)
	if err != nil {
		t.Fatalf("Error al guardar JSON: %v", err)
	}

	resultado, err := LeerJSONDesde(ruta)
	if err != nil {
		t.Fatalf("Error al leer JSON: %v", err)
	}

	if resultado != producto {
		t.Errorf("Los productos no coinciden: esperado %+v, obtenido %+v", producto, resultado)
	}
}

// Comprueba que se gestione correctamente un archivo inexistente.
func TestLeerJSONArchivoInexistente(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "inexistente.json")

	_, err := LeerJSONDesde(ruta)

	if err == nil {
		t.Error("Se esperaba un error al leer un archivo inexistente")
	}
}

// Comprueba que se rechace un archivo JSON mal formado.
func TestLeerJSONInvalido(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "invalido.json")

	err := os.WriteFile(ruta, []byte("{JSON incorrecto"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	_, err = LeerJSONDesde(ruta)

	if err == nil {
		t.Error("Se esperaba un error al leer JSON inválido")
	}
}

// Comprueba que se pueda guardar un archivo JSON válido.
func TestGuardarJSON(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "producto.json")

	producto := Producto{
		Nombre: "Mouse",
		Precio: 15,
		Stock:  10,
	}

	err := GuardarJSONEn(ruta, producto)
	if err != nil {
		t.Fatalf("No se pudo guardar el producto: %v", err)
	}

	if _, err := os.Stat(ruta); err != nil {
		t.Error("El archivo JSON no fue creado")
	}
}
