// Los valores (`value`) son el contrato con la API y por eso se mantienen en inglés.
export type Operation =
  | 'add' | 'subtract' | 'multiply' | 'divide' | 'power' | 'sqrt' | 'percentage'

export interface OperationInfo {
  value: Operation
  label: string
  unary: boolean // true => solo necesita el primer número
}

export const OPERATIONS: OperationInfo[] = [
  { value: 'add', label: 'Suma (a + b)', unary: false },
  { value: 'subtract', label: 'Resta (a − b)', unary: false },
  { value: 'multiply', label: 'Multiplicación (a × b)', unary: false },
  { value: 'divide', label: 'División (a ÷ b)', unary: false },
  { value: 'power', label: 'Potencia (a^b)', unary: false },
  { value: 'percentage', label: 'Porcentaje (a % de b)', unary: false },
  { value: 'sqrt', label: 'Raíz cuadrada (√a)', unary: true },
]
