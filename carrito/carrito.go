package carrito

import (
	"errors"

	"GoShop/productos"
)

// ItemCarrito representa un producto agregado al carrito.
type ItemCarrito struct {
	producto *productos.Producto
	cantidad int
}

// Carrito almacena los productos seleccionados por el cliente.
type Carrito struct {
	items []ItemCarrito
}

// NuevoCarrito es el constructor del carrito.
func NuevoCarrito() *Carrito {
	return &Carrito{
		items: []ItemCarrito{},
	}
}

// AgregarProducto incorpora un producto al carrito.
func (c *Carrito) AgregarProducto(p *productos.Producto, cantidad int) error {
	if p == nil {
		return errors.New("el producto no puede ser nulo")
	}

	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor que cero")
	}

	// Si el producto ya existe, aumenta su cantidad.
	for i := range c.items {
		if c.items[i].producto == p {
			c.items[i].cantidad += cantidad
			return nil
		}
	}

	// Si es un producto nuevo, lo agrega al carrito.
	item := ItemCarrito{
		producto: p,
		cantidad: cantidad,
	}

	c.items = append(c.items, item)

	return nil
}

// ObtenerItems devuelve una copia de los artículos del carrito.
func (c *Carrito) ObtenerItems() []ItemCarrito {
	copia := make([]ItemCarrito, len(c.items))
	copy(copia, c.items)
	return copia
}

// ObtenerCantidad devuelve el número de productos diferentes.
func (c *Carrito) ObtenerCantidad() int {
	return len(c.items)
}

// CalcularSubtotal calcula el importe de todos los productos.
func (c *Carrito) CalcularSubtotal() float64 {
	total := 0.0

	for _, item := range c.items {
		total += item.producto.Precio() * float64(item.cantidad)
	}

	return total
}

// ObtenerNombre devuelve el nombre del producto de un artículo.
func (i ItemCarrito) ObtenerNombre() string {
	return i.producto.Nombre()
}

// ObtenerPrecio devuelve el precio unitario.
func (i ItemCarrito) ObtenerPrecio() float64 {
	return i.producto.Precio()
}

// ObtenerCantidad devuelve las unidades seleccionadas.
func (i ItemCarrito) ObtenerCantidad() int {
	return i.cantidad
}

// CalcularSubtotal calcula el subtotal de un artículo.
func (i ItemCarrito) CalcularSubtotal() float64 {
	return i.producto.Precio() * float64(i.cantidad)
}

// FUNCIONES DE COMPATIBILIDAD CON LA VERSION ANTERIOR.

// ValidarCantidad comprueba que la cantidad sea positiva.
func ValidarCantidad(cantidad int) bool {
	return cantidad > 0
}

// CalcularSubtotal calcula el subtotal de un producto.
func CalcularSubtotal(precio float64, cantidad int) float64 {
	return precio * float64(cantidad)
}

// CalcularTotalCarrito suma los subtotales anteriores.
func CalcularTotalCarrito(subtotales []float64) float64 {
	total := 0.0

	for _, subtotal := range subtotales {
		total += subtotal
	}

	return total
}
