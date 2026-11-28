# Calculadora Full-Stack

Aplicación de calculadora con un frontend en **React + TypeScript** y un backend
(microservicio REST) en **Go**. El frontend envía cada cálculo al backend; el
navegador no hace ninguna operación matemática.

## Estructura del proyecto

```
backend/
  main.go                  # punto de entrada (configuración y servidor)
  internal/calc/           # lógica aritmética pura + pruebas unitarias
  internal/api/            # handlers HTTP + pruebas (httptest)
frontend/
  src/api.ts               # único archivo que se comunica con el backend
  src/validate.ts          # validación de entradas y formato del resultado
  src/operations.ts        # lista de operaciones que muestra la interfaz
  src/App.tsx              # interfaz de usuario
Dockerfile                 # una sola imagen: Go sirve la API y el frontend
```

## Requisitos

Go 1.22 o superior y Node.js 18 o superior (o solo Docker).

## Ejecución en desarrollo

Se necesitan **dos terminales** abiertas al mismo tiempo.

```bash
# Terminal 1 - backend en el puerto 8080
cd backend
go run .

# Terminal 2 - frontend en el puerto 5173 (redirige /api al puerto 8080)
cd frontend
npm install
npm run dev
```

Abre http://localhost:5173

## Ejecución con Docker

```bash
docker build -t calculator .
docker run --rm -p 8080:8080 calculator
```

Abre http://localhost:8080

## Pruebas y cobertura

```bash
# Backend
cd backend
go test ./... -cover
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html   # reporte visual

# Frontend (reporte visual en frontend/coverage/index.html)
cd frontend
npm test
npm run test:coverage
```

### Resultados de cobertura

| Capa     | Comando                     |
|----------|-----------------------------|
| Backend  | `go test ./... -cover`      |
| Frontend | `npm run test:coverage`     |


| Capa     | Módulo                 | Cobertura |
|----------|------------------------|-----------|
| Backend  | `internal/calc`        | 100 %     |
| Backend  | `internal/api`         | 96.2 %    |
| Frontend | `src/*.ts` (All files) | 78.57 %   |

## API

`POST /api/v1/calculate` con `Content-Type: application/json`

| Campo       | Tipo   | Notas                                                                      |
|-------------|--------|----------------------------------------------------------------------------|
| `operation` | string | `add`, `subtract`, `multiply`, `divide`, `power`, `sqrt`, `percentage`     |
| `a`         | número | obligatorio                                                                |
| `b`         | número | obligatorio, excepto en `sqrt`                                             |

Los nombres de las operaciones se mantienen en inglés porque forman parte del
contrato de la API; los mensajes de error y la interfaz están en español.
`percentage` significa "a por ciento de b" (`a / 100 * b`).

### Ejemplos

```bash
curl -X POST localhost:8080/api/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"operation":"add","a":2,"b":3}'
# 200 {"result":5}

curl -X POST localhost:8080/api/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"operation":"sqrt","a":81}'
# 200 {"result":9}

curl -X POST localhost:8080/api/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"operation":"divide","a":1,"b":0}'
# 422 {"error":"no se puede dividir entre cero"}
```

> En Windows PowerShell usa `curl.exe` y escapa las comillas dobles
> (`-d "{\"operation\":\"add\",\"a\":2,\"b\":3}"`).

### Códigos de respuesta

| Código | Significado                                                                       |
|--------|-----------------------------------------------------------------------------------|
| 200    | `{"result": <número>}`                                                            |
| 400    | Petición mal formada: JSON inválido, campo faltante, operación o campo desconocido |
| 422    | Petición válida pero matemáticamente imposible: división entre cero, raíz de negativo, desbordamiento |
| 405    | Método HTTP incorrecto                                                            |

Además: `GET /health` devuelve `{"status":"ok"}`.

## Decisiones de diseño y supuestos

- **Solo la librería estándar de Go.** Desde Go 1.22, `ServeMux` soporta enrutamiento por método HTTP, por lo que no hace falta un framework.
- **Separación en capas.** `calc` es lógica pura (sin HTTP) y por eso es muy fácil de probar; `api` solo traduce entre HTTP y `calc`.
- **`b` es un puntero** para distinguir "no enviado" de `0`. Si falta, se responde 400 en lugar de calcular silenciosamente con 0.
- **400 vs 422.** 400 indica una petición mal formada; 422 indica una petición bien formada pero matemáticamente indefinida.
- **JSON estricto.** Se rechazan campos desconocidos y el cuerpo se limita a 1 MB.
- **Resultados no finitos** (NaN, ±Inf, desbordamiento) se tratan como error porque JSON no puede representarlos.
- **Punto flotante.** El backend usa `float64`; la interfaz redondea a 15 cifras significativas (el límite fiable de un `float64`) para ocultar ruido como `0.30000000000000004`. Para dinero convendría una librería decimal.
- **Validación en el frontend** solo mejora la experiencia de uso; el backend siempre vuelve a validar y es la fuente de verdad.
- **Errores de conexión amigables.** Si el backend está apagado o no responde con JSON, la interfaz muestra un mensaje claro en lugar de un error técnico del navegador.
- **Una sola frontera `/api`.** Vite redirige `/api` en desarrollo; en Docker, Go sirve los archivos compilados, por lo que no hace falta configurar CORS.
- **Interfaz tipo formulario** (en lugar de teclado numérico): es más clara, más accesible y más fácil de mantener.
- **Fuera de alcance** (a propósito): autenticación, historial, persistencia y teclado tipo calculadora.
