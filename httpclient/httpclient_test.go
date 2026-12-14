package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Comprueba que se pueda realizar una solicitud HTTP.
func TestConsultarServicio(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Se esperaba GET, se recibió %s", r.Method)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"mensaje":"Solicitud correcta"}`))
	}))
	defer servidor.Close()

	cliente := servidor.Client()

	codigo, datos, err := ConsultarServicio(context.Background(), cliente, servidor.URL)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if codigo != http.StatusOK {
		t.Errorf("Se esperaba código 200, se obtuvo %d", codigo)
	}

	if string(datos) != `{"mensaje":"Solicitud correcta"}` {
		t.Errorf("Respuesta inesperada: %s", string(datos))
	}
}

// Comprueba que se pueda recibir un código HTTP de error.
func TestConsultarServicioErrorHTTP(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "No autorizado", http.StatusUnauthorized)
	}))
	defer servidor.Close()

	codigo, _, err := ConsultarServicio(
		context.Background(),
		servidor.Client(),
		servidor.URL,
	)

	if err != nil {
		t.Fatalf("No se esperaba un error de transporte: %v", err)
	}

	if codigo != http.StatusUnauthorized {
		t.Errorf("Se esperaba código 401, se obtuvo %d", codigo)
	}
}

// Comprueba que no se acepte un cliente nulo.
func TestClienteNulo(t *testing.T) {
	_, _, err := ConsultarServicio(
		context.Background(),
		nil,
		"https://example.com",
	)

	if err == nil {
		t.Error("Se esperaba un error por cliente nulo")
	}
}

// Comprueba que se gestione una URL inválida.
func TestURLInvalida(t *testing.T) {
	cliente := &http.Client{}

	_, _, err := ConsultarServicio(
		context.Background(),
		cliente,
		"://url-invalida",
	)

	if err == nil {
		t.Error("Se esperaba un error por URL inválida")
	}
}
