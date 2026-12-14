package rest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Reinicia los datos para que cada prueba sea independiente.
func prepararDatos() {
	mu.Lock()
	defer mu.Unlock()

	productos = []Producto{
		{ID: 1, Nombre: "Laptop", Precio: 650},
		{ID: 2, Nombre: "Mouse", Precio: 15},
	}

	siguienteID = 3
}

// Comprueba que se puedan consultar los productos.
func TestObtenerProductos(t *testing.T) {
	prepararDatos()

	req := httptest.NewRequest(http.MethodGet, "/productos", nil)
	rec := httptest.NewRecorder()

	ProductosHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Se esperaba código 200, se obtuvo %d", rec.Code)
	}

	var resultado []Producto

	if err := json.Unmarshal(rec.Body.Bytes(), &resultado); err != nil {
		t.Fatal(err)
	}

	if len(resultado) != 2 {
		t.Errorf("Se esperaban 2 productos, se obtuvieron %d", len(resultado))
	}
}

// Comprueba que se pueda registrar un producto.
func TestCrearProducto(t *testing.T) {
	prepararDatos()

	nuevo := Producto{
		Nombre: "Teclado",
		Precio: 25,
	}

	body, _ := json.Marshal(nuevo)

	req := httptest.NewRequest(http.MethodPost, "/productos", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	ProductosHandler(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Se esperaba código 201, se obtuvo %d", rec.Code)
	}

	var resultado Producto

	if err := json.Unmarshal(rec.Body.Bytes(), &resultado); err != nil {
		t.Fatal(err)
	}

	if resultado.ID != 3 {
		t.Errorf("Se esperaba ID 3, se obtuvo %d", resultado.ID)
	}
}

// Comprueba que se pueda actualizar un producto.
func TestActualizarProducto(t *testing.T) {
	prepararDatos()

	actualizado := Producto{
		ID:     1,
		Nombre: "Laptop Gamer",
		Precio: 900,
	}

	body, _ := json.Marshal(actualizado)

	req := httptest.NewRequest(http.MethodPut, "/productos", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	ProductosHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Se esperaba código 200, se obtuvo %d", rec.Code)
	}
}

// Comprueba que se pueda eliminar un producto.
func TestEliminarProducto(t *testing.T) {
	prepararDatos()

	req := httptest.NewRequest(http.MethodDelete, "/productos?id=1", nil)
	rec := httptest.NewRecorder()

	ProductosHandler(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("Se esperaba código 204, se obtuvo %d", rec.Code)
	}

	mu.RLock()
	defer mu.RUnlock()

	if len(productos) != 1 {
		t.Errorf("Se esperaba 1 producto restante, se obtuvieron %d", len(productos))
	}
}

// Comprueba que se rechacen datos JSON inválidos.
func TestDatosInvalidos(t *testing.T) {
	prepararDatos()

	req := httptest.NewRequest(
		http.MethodPost,
		"/productos",
		bytes.NewBufferString("{json incorrecto"),
	)

	rec := httptest.NewRecorder()

	ProductosHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Se esperaba código 400, se obtuvo %d", rec.Code)
	}
}

// Comprueba que se rechacen productos con nombre vacío.
func TestNombreVacio(t *testing.T) {
	prepararDatos()

	nuevo := Producto{
		Nombre: "   ",
		Precio: 20,
	}

	body, _ := json.Marshal(nuevo)

	req := httptest.NewRequest(http.MethodPost, "/productos", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	ProductosHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Se esperaba código 400, se obtuvo %d", rec.Code)
	}
}

// Comprueba que se rechacen precios negativos.
func TestPrecioNegativo(t *testing.T) {
	prepararDatos()

	nuevo := Producto{
		Nombre: "Monitor",
		Precio: -100,
	}

	body, _ := json.Marshal(nuevo)

	req := httptest.NewRequest(http.MethodPost, "/productos", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	ProductosHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Se esperaba código 400, se obtuvo %d", rec.Code)
	}
}

// Comprueba que se rechacen métodos HTTP no permitidos.
func TestMetodoNoPermitido(t *testing.T) {
	prepararDatos()

	req := httptest.NewRequest(http.MethodPatch, "/productos", nil)
	rec := httptest.NewRecorder()

	ProductosHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("Se esperaba código 405, se obtuvo %d", rec.Code)
	}
}

// Comprueba que se puedan atender solicitudes simultáneas.
func TestSolicitudesConcurrentes(t *testing.T) {
	prepararDatos()

	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			req := httptest.NewRequest(http.MethodGet, "/productos", nil)
			rec := httptest.NewRecorder()

			ProductosHandler(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("Se esperaba código 200, se obtuvo %d", rec.Code)
			}
		}()
	}

	wg.Wait()
}
