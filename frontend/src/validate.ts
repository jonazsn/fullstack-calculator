/** Convierte el texto del usuario en un número finito, o devuelve null si no es válido. */
export function parseNumber(input: string): number | null {
  const trimmed = input.trim()
  if (trimmed === '') return null
  const n = Number(trimmed)
  return Number.isFinite(n) ? n : null
}

/** Oculta el ruido de punto flotante, p. ej. 0.30000000000000004 -> "0.3".
 *  Usa 15 cifras significativas: es lo máximo que un float64 garantiza representar. */
export function formatResult(n: number): string {
  return String(Number(n.toPrecision(15)))
}
