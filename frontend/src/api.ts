import type { Operation } from './operations'

export const SERVER_UNAVAILABLE =
  'No se pudo conectar con el servidor. Verifica que el backend esté en ejecución e inténtalo de nuevo.'

/**
 * Llama al backend. Lanza un Error con un mensaje legible para el usuario:
 * el del servidor si la petición fue rechazada, o uno amable si no hay conexión.
 */
export async function calculate(operation: Operation, a: number, b?: number): Promise<number> {
  let res: Response
  try {
    res = await fetch('/api/v1/calculate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ operation, a, b }), // b se omite si es undefined
    })
  } catch {
    throw new Error(SERVER_UNAVAILABLE) // red caída o servidor apagado
  }

  let data: { result?: number; error?: string }
  try {
    data = await res.json()
  } catch {
    // Sin JSON: típico de un proxy/servidor caído (errores 5xx sin cuerpo).
    throw new Error(SERVER_UNAVAILABLE)
  }
  if (!res.ok || typeof data.result !== 'number') {
    throw new Error(data.error ?? 'La solicitud falló. Inténtalo de nuevo.')
  }
  return data.result
}
