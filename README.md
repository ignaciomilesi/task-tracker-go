# Task Tracker Go

API REST para administrar pendientes técnicos y su trazabilidad mediante usuarios, sectores, avances, adjuntos, documentos y códigos de identificación o SAP.

Este proyecto fue diseñado como una muestra de mis conocimientos en desarrollo backend con Go, arquitectura por capas, diseño de APIs REST, persistencia relacional y organización de sistemas mantenibles.

## Qué demuestra este proyecto

- Diseño e implementación de una API REST con Go y Gin.
- Separación de responsabilidades mediante handlers, servicios y repositorios.
- Modelado relacional en SQLite, incluyendo claves foráneas y relaciones muchos a muchos.
- Composición modular de rutas y dependencias.
- Validación de solicitudes y transformación de errores HTTP.
- Manejo de contexto, paginación y consultas parametrizadas.
- Configuración mediante variables de entorno.
- Organización de código orientada al mantenimiento y a la extensión de funcionalidades.

## Tecnologías

- Go 1.25.1
- Gin como framework HTTP
- SQLite mediante `go-sqlite3`
- `sqlx` para el acceso a datos
- `godotenv` para la carga de variables de entorno

## Objetivo del sistema

Task Tracker permite registrar una solicitud de trabajo y hacer seguimiento de su evolución:

- Un usuario solicita un pendiente.
- El pendiente puede asignarse a otro usuario.
- Se pueden agregar avances y adjuntos.
- Se puede vincular documentación técnica, códigos SAP y códigos ID.
- El estado puede actualizarse hasta marcar el pendiente como finalizado.
- Las entidades pueden consultarse individualmente o mediante filtros y paginación.

## Arquitectura

```mermaid
flowchart LR
    C[Cliente HTTP] --> H[Handler]
    H --> S[Service]
    S --> R[Repo]
    R --> DB[(SQLite)]

    M[Modulo] --> H
    M --> S
    M --> R
```

El flujo de una solicitud sigue esta separación:

1. **Handler:** recibe la solicitud HTTP, valida parámetros y adapta las respuestas.
2. **Service:** contiene la lógica de aplicación y coordina las operaciones.
3. **Repo:** ejecuta las consultas y representa el acceso a SQLite.
4. **Storage:** administra la conexión y traduce errores frecuentes de la base de datos.
5. **Modulo:** compone las dependencias y registra las rutas públicas.

Esta estructura permite cambiar o reemplazar partes del sistema sin mezclar la lógica HTTP, las reglas de negocio y el acceso a datos.

## Estructura del proyecto

```text
.
├── main.go                 # Configuración, conexión, servidor y registro de módulos
├── database/
│   ├── esquema.sql         # Definición completa del modelo relacional
│   └── init.go             # Inicialización de la base SQLite
├── infra/
│   └── storage/
│       ├── sqlite.go       # Conexión y operaciones comunes de persistencia
│       └── error.go        # Errores propios del almacenamiento
└── internal/
    ├── dto/                # Contratos de entrada y salida
    ├── handler/            # Adaptadores HTTP y validación de solicitudes
    ├── help/               # Documentación ejecutable de la API
    ├── model/              # Entidades y errores del dominio
    ├── modulo/             # Composición de servicios, repositorios y rutas
    ├── repo/               # Acceso a datos con sqlx
    └── service/            # Reglas de negocio
```

## Modelo de datos

Las entidades principales son:

- `sector` y `usuario`.
- `pendientes` con solicitante, asignado, fecha, cierre y estado.
- `avance` para registrar progresos.
- `adjunto` para vincular archivos.
- `codigo_ID` con estado y fechas asociadas.
- `codigo_SAP` con descripción.
- `documento` con información técnica y rutas de ubicación o respaldo.

Las relaciones están representadas mediante:

- Claves foráneas entre usuarios, sectores y pendientes.
- Eliminación en cascada de avances y adjuntos asociados a un pendiente.
- Tablas intermedias para vincular pendientes con documentos, códigos SAP y códigos ID.

## Decisiones técnicas destacadas

- **SQLite:** permite mantener una solución portable y simple para un entorno local o de demostración.
- **Arquitectura por capas:** reduce el acoplamiento y facilita incorporar nuevas entidades o módulos.
- **`sqlx`:** conserva SQL explícito sin imponer una capa ORM pesada.
- **Contextos HTTP:** permiten propagar la ejecución y cancelar operaciones vinculadas a una solicitud.
- **Módulos:** hacen explícita la composición de repositorios, servicios, handlers y rutas.
- **Errores propios:** el storage distingue registros existentes, registros inexistentes y referencias inválidas.
- **Claves foráneas activadas:** protege la integridad referencial de los datos.

## Configuración

Crear un archivo `.env` en la raíz del proyecto:

```env
DATABASE_PATH=./database/app.db
PORT=8080
```

- `DATABASE_PATH` es obligatorio.
- `PORT` es opcional y utiliza `8080` si no está definido.

## Inicialización y ejecución

Inicializar la base de datos:

```powershell
go run ./database
```

El programa de inicialización lee `database/esquema.sql` y crea las tablas que todavía no existen en `database/app.db`. Actualmente el esquema no implementa migraciones avanzadas ni modificación de tablas existentes.

Iniciar la API:

```powershell
go run .
```

El servidor estará disponible en:

```text
http://localhost:8080/api
```

## Uso de la API

La ayuda completa está disponible desde:

```text
GET /api/help
```

Ejemplo para crear un pendiente:

```http
POST /api/pendiente
Content-Type: application/json

{
  "titulo": "Reparar tablero eléctrico",
  "descripcion": "Diagnóstico y reemplazo de componentes",
  "solicitante_id": 1,
  "fecha_pedido": "04/12/2026",
  "mail_path": null
}
```

El formato esperado para las fechas de esta API es `DD/MM/YYYY`.

Las principales áreas disponibles son:

- `/api/codigo_id`
- `/api/codigo_sap`
- `/api/documento`
- `/api/pendiente`
- `/api/usuario`
- `/api/sector`

El prefijo `/api` contiene todas las rutas públicas.

## Ejemplo de flujo

```text
POST /api/pendiente
        ↓
Handler valida JSON y formato de fecha
        ↓
Service aplica reglas de negocio
        ↓
Repo persiste el pendiente
        ↓
Handler responde 201 con Location
```
