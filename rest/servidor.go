package rest

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Producto struct {
	ID     int     `json:"id"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
}

type SolicitudCarrito struct {
	ProductoID int `json:"producto_id"`
	Cantidad   int `json:"cantidad"`
}

type ItemCarrito struct {
	Producto Producto `json:"producto"`
	Cantidad int      `json:"cantidad"`
	Subtotal float64  `json:"subtotal"`
}

type ResumenCompra struct {
	Items    []ItemCarrito `json:"items"`
	Subtotal float64       `json:"subtotal"`
	IVA      float64       `json:"iva"`
	Total    float64       `json:"total"`
}

type SolicitudCompra struct {
	IVA float64 `json:"iva"`
}

var (
	mu sync.RWMutex

	productos = []Producto{
		{ID: 1, Nombre: "Laptop", Precio: 650},
		{ID: 2, Nombre: "Mouse", Precio: 15},
	}

	siguienteID = 3
	carrito     = make(map[int]int)
)

func responderJSON(w http.ResponseWriter, codigo int, datos interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(datos)
}

func responderError(w http.ResponseWriter, codigo int, mensaje string) {
	responderJSON(w, codigo, map[string]string{"error": mensaje})
}

func decodificarJSON(r *http.Request, destino interface{}) error {
	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()
	return decodificador.Decode(destino)
}

func precioValido(precio float64) bool {
	return precio >= 0 && !math.IsNaN(precio) && !math.IsInf(precio, 0)
}

// Servicios 1, 2, 3 y 4: GET, POST, PUT y DELETE de productos.
func ProductosHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		mu.RLock()
		resultado := make([]Producto, len(productos))
		copy(resultado, productos)
		mu.RUnlock()

		responderJSON(w, http.StatusOK, resultado)

	case http.MethodPost:
		var nuevo Producto

		if err := decodificarJSON(r, &nuevo); err != nil {
			responderError(w, http.StatusBadRequest, "Datos JSON inválidos")
			return
		}

		if strings.TrimSpace(nuevo.Nombre) == "" || !precioValido(nuevo.Precio) {
			responderError(w, http.StatusBadRequest, "Nombre o precio inválido")
			return
		}

		mu.Lock()
		nuevo.ID = siguienteID
		siguienteID++
		nuevo.Nombre = strings.TrimSpace(nuevo.Nombre)
		productos = append(productos, nuevo)
		mu.Unlock()

		responderJSON(w, http.StatusCreated, nuevo)

	case http.MethodPut:
		var actualizado Producto

		if err := decodificarJSON(r, &actualizado); err != nil {
			responderError(w, http.StatusBadRequest, "Datos JSON inválidos")
			return
		}

		if actualizado.ID <= 0 ||
			strings.TrimSpace(actualizado.Nombre) == "" ||
			!precioValido(actualizado.Precio) {
			responderError(w, http.StatusBadRequest, "Datos del producto inválidos")
			return
		}

		actualizado.Nombre = strings.TrimSpace(actualizado.Nombre)

		mu.Lock()
		defer mu.Unlock()

		for i, p := range productos {
			if p.ID == actualizado.ID {
				productos[i] = actualizado
				responderJSON(w, http.StatusOK, actualizado)
				return
			}
		}

		responderError(w, http.StatusNotFound, "Producto no encontrado")

	case http.MethodDelete:
		id, err := strconv.Atoi(r.URL.Query().Get("id"))

		if err != nil || id <= 0 {
			responderError(w, http.StatusBadRequest, "ID inválido")
			return
		}

		mu.Lock()
		defer mu.Unlock()

		for i, p := range productos {
			if p.ID == id {
				productos = append(productos[:i], productos[i+1:]...)
				delete(carrito, id)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		responderError(w, http.StatusNotFound, "Producto no encontrado")

	default:
		w.Header().Set("Allow", "GET, POST, PUT, DELETE")
		responderError(w, http.StatusMethodNotAllowed, "Método no permitido")
	}
}

// Servicio 5: consulta el detalle de un producto por su ID.
func ProductoDetalleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		responderError(w, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	idTexto := strings.TrimPrefix(r.URL.Path, "/productos/")
	id, err := strconv.Atoi(idTexto)

	if err != nil || id <= 0 {
		responderError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	mu.RLock()
	defer mu.RUnlock()

	for _, p := range productos {
		if p.ID == id {
			responderJSON(w, http.StatusOK, p)
			return
		}
	}

	responderError(w, http.StatusNotFound, "Producto no encontrado")
}

// Servicios 6 y 7: consultar y agregar productos al carrito.
func CarritoHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		mu.RLock()
		items := make([]ItemCarrito, 0, len(carrito))
		subtotal := 0.0

		for id, cantidad := range carrito {
			for _, p := range productos {
				if p.ID == id {
					importe := p.Precio * float64(cantidad)
					items = append(items, ItemCarrito{
						Producto: p,
						Cantidad: cantidad,
						Subtotal: importe,
					})
					subtotal += importe
					break
				}
			}
		}
		mu.RUnlock()

		responderJSON(w, http.StatusOK, map[string]interface{}{
			"items":    items,
			"subtotal": subtotal,
		})

	case http.MethodPost:
		var solicitud SolicitudCarrito

		if err := decodificarJSON(r, &solicitud); err != nil {
			responderError(w, http.StatusBadRequest, "Datos JSON inválidos")
			return
		}

		if solicitud.ProductoID <= 0 || solicitud.Cantidad <= 0 {
			responderError(w, http.StatusBadRequest, "Producto o cantidad inválidos")
			return
		}

		mu.Lock()
		defer mu.Unlock()

		existe := false

		for _, p := range productos {
			if p.ID == solicitud.ProductoID {
				existe = true
				break
			}
		}

		if !existe {
			responderError(w, http.StatusNotFound, "Producto no encontrado")
			return
		}

		carrito[solicitud.ProductoID] += solicitud.Cantidad

		responderJSON(w, http.StatusOK, map[string]string{
			"mensaje": "Producto agregado al carrito",
		})

	default:
		w.Header().Set("Allow", "GET, POST")
		responderError(w, http.StatusMethodNotAllowed, "Método no permitido")
	}
}

// Servicio 8: procesa una compra utilizando los productos del carrito.
func ComprasHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		responderError(w, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	var solicitud SolicitudCompra

	if err := decodificarJSON(r, &solicitud); err != nil {
		responderError(w, http.StatusBadRequest, "Datos JSON inválidos")
		return
	}

	if solicitud.IVA < 0 || solicitud.IVA > 100 ||
		math.IsNaN(solicitud.IVA) || math.IsInf(solicitud.IVA, 0) {
		responderError(w, http.StatusBadRequest, "El IVA debe estar entre 0 y 100")
		return
	}

	mu.Lock()
	defer mu.Unlock()

	items := make([]ItemCarrito, 0, len(carrito))
	subtotal := 0.0

	for id, cantidad := range carrito {
		for _, p := range productos {
			if p.ID == id {
				importe := p.Precio * float64(cantidad)
				items = append(items, ItemCarrito{
					Producto: p,
					Cantidad: cantidad,
					Subtotal: importe,
				})
				subtotal += importe
				break
			}
		}
	}

	if len(items) == 0 {
		responderError(w, http.StatusBadRequest, "El carrito está vacío")
		return
	}

	impuesto := subtotal * (solicitud.IVA / 100)
	resumen := ResumenCompra{
		Items:    items,
		Subtotal: subtotal,
		IVA:      impuesto,
		Total:    subtotal + impuesto,
	}

	carrito = make(map[int]int)

	responderJSON(w, http.StatusOK, resumen)
}

// IniciarServidor registra los ocho servicios web e inicia el servidor.
func IniciarServidor() {
	mux := http.NewServeMux()

	mux.HandleFunc("/productos", ProductosHandler)
	mux.HandleFunc("/productos/", ProductoDetalleHandler)
	mux.HandleFunc("/carrito", CarritoHandler)
	mux.HandleFunc("/compras", ComprasHandler)

	servidor := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("Servidor REST iniciado en http://localhost:8080")
	fmt.Println("Servicios disponibles: productos, detalle, carrito y compras")

	if err := servidor.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		fmt.Printf("Error al iniciar el servidor: %v\n", err)
	}
}
