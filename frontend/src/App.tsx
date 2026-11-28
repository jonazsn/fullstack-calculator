import { FormEvent, useState } from 'react'
import { calculate } from './api'
import { OPERATIONS, Operation } from './operations'
import { formatResult, parseNumber } from './validate'

export default function App() {
  const [operation, setOperation] = useState<Operation>('add')
  const [a, setA] = useState('')
  const [b, setB] = useState('')
  const [result, setResult] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  const unary = OPERATIONS.find((o) => o.value === operation)!.unary

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setResult(null)
    setError(null)

    const numA = parseNumber(a)
    const numB = parseNumber(b)
    if (numA === null) return setError('Ingresa un número válido en "a".')
    if (!unary && numB === null) return setError('Ingresa un número válido en "b".')

    setLoading(true)
    try {
      const value = await calculate(operation, numA, unary ? undefined : numB!)
      setResult(formatResult(value))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Ocurrió un error inesperado.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <main className="card">
      <h1>Calculadora</h1>
      <form onSubmit={handleSubmit} noValidate>
        <label>
          Operación
          <select value={operation} onChange={(e) => setOperation(e.target.value as Operation)}>
            {OPERATIONS.map((o) => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>
        </label>
        <label>
          Primer número (a)
          <input inputMode="decimal" value={a} onChange={(e) => setA(e.target.value)} />
        </label>
        {!unary && (
          <label>
            Segundo número (b)
            <input inputMode="decimal" value={b} onChange={(e) => setB(e.target.value)} />
          </label>
        )}
        <button type="submit" disabled={loading}>{loading ? 'Calculando…' : 'Calcular'}</button>
      </form>
      <div aria-live="polite">
        {result !== null && <p className="result">= {result}</p>}
        {error && <p className="error" role="alert">{error}</p>}
      </div>
    </main>
  )
}
