# GoShop – Sistema de Comercio Electrónico

**Proyecto académico individual**  
**Lenguaje:** Go (Golang)  
**Fecha:** 14 de diciembre de 2026  
**Autor:** Alexander Macias  
**Repositorio:** https://github.com/LexMau/GoShop.git

## 1. Descripción del proyecto

GoShop es un sistema de comercio electrónico desarrollado en Go, cuyo propósito es integrar funcionalidades de gestión de productos, administración de un carrito de compras, procesamiento de compras y comunicación mediante servicios web.

El proyecto aplica conceptos de programación orientada a objetos, modularidad, concurrencia, serialización de datos y desarrollo de servicios HTTP y REST.

## 2. Objetivo general

Desarrollar un sistema de comercio electrónico modular que permita gestionar productos y compras, integrando herramientas y conceptos del lenguaje Go para resolver operaciones propias de una aplicación comercial.

## 3. Funcionalidades principales

- Visualización y administración de productos.
- Registro y validación de productos.
- Agregación de productos al carrito.
- Cálculo de subtotales e impuestos.
- Procesamiento de compras.
- Almacenamiento y recuperación de información mediante JSON.
- Consumo de servicios HTTP externos.
- Servidor REST para gestionar las operaciones del sistema.
- Ejecución de tareas concurrentes mediante goroutines, canales y operaciones atómicas.

## 4. Servicios web REST

El servidor REST utiliza el puerto 8080 y ofrece ocho operaciones:

| N.º | Método | Endpoint | Funcionalidad |
|---|---|---|---|
| 1 | GET | `/productos` | Consultar catálogo |
| 2 | POST | `/productos` | Registrar productos |
| 3 | PUT | `/productos` | Actualizar productos |
| 4 | DELETE | `/productos?id=3` | Eliminar productos |
| 5 | GET | `/productos/1` | Consultar detalle |
| 6 | GET | `/carrito` | Consultar carrito |
| 7 | POST | `/carrito` | Agregar productos al carrito |
| 8 | POST | `/compras` | Procesar compras |

Los servicios permiten consultar información, administrar productos, gestionar el carrito y calcular el total de una compra con el porcentaje de IVA indicado.

## 5. Tecnologías utilizadas

- **Go:** lenguaje principal de desarrollo.
- **JSON:** formato de serialización e intercambio de información.
- **HTTP:** comunicación con servicios externos.
- **REST:** arquitectura para exponer funcionalidades del aplicativo.
- **Goroutines:** ejecución concurrente.
- **Canales:** comunicación entre goroutines.
- **Operaciones atómicas:** gestión segura de operaciones compartidas.
- **PowerShell:** ejecución y pruebas de los servicios en Windows.

## 6. Estructura del proyecto

```text
GoShop/
│
├── carrito/
├── compras/
├── concurrencias/
├── httpclient/
├── json/
├── productos/
├── rest/
│
├── main.go
├── go.mod
└── README.md
```

Cada paquete contiene funcionalidades específicas para facilitar la organización, mantenimiento y reutilización del código.

## 7. Requisitos de instalación

- Go 1.21 o superior.
- Visual Studio Code u otro editor compatible.
- PowerShell o una terminal.
- Conexión a Internet para probar el cliente HTTP externo.

## 8. Instalación y ejecución

Clonar el repositorio:

```bash
git clone [URL_DEL_REPOSITORIO]
```

Ingresar a la carpeta:

```bash
cd GoShop
```

Ejecutar el programa:

```bash
go run .
```

## 9. Ejecución de pruebas

Para ejecutar todas las pruebas:

```bash
go test -count=1 ./...
```

Para compilar todos los paquetes:

```bash
go build ./...
```

Para analizar el código:

```bash
go vet ./...
```

## 10. Resultados de las pruebas

Durante la verificación del proyecto se obtuvieron los siguientes resultados:

- Las pruebas automatizadas de los paquetes finalizaron correctamente.
- La compilación completa se realizó sin errores.
- El análisis estático mediante `go vet` finalizó sin advertencias.
- Se verificaron manualmente las operaciones REST.
- Se comprobó el almacenamiento y recuperación de información JSON.
- Se comprobó el consumo de un servicio HTTP externo.
- Se verificó el cálculo de una compra con IVA y el vaciado posterior del carrito.

## 11. Limitaciones

- La información del catálogo, carrito y compras del servidor REST se mantiene en memoria.
- El sistema todavía no utiliza una base de datos persistente.
- El cliente HTTP depende de la disponibilidad del servicio externo.
- La ejecución del detector de condiciones de carrera requiere un compilador C compatible con CGO en el entorno utilizado.
- El proyecto constituye una implementación académica y no una plataforma comercial lista para producción.

## 12. Conclusión

El desarrollo de GoShop permitió integrar diferentes conceptos de programación en Go mediante una aplicación práctica de comercio electrónico. Durante su implementación se trabajó con estructuras, funciones, paquetes, interfaces, manejo de errores, concurrencia, serialización JSON y servicios web.

Las pruebas realizadas permitieron verificar el funcionamiento de las principales operaciones del sistema y comprobar la comunicación entre sus diferentes módulos.

El proyecto también permitió identificar aspectos que podrían mejorarse en futuras versiones, especialmente la incorporación de una base de datos, autenticación de usuarios, persistencia de compras y mecanismos adicionales de seguridad.

**GoShop representa la integración práctica de los conocimientos adquiridos durante la asignatura.**