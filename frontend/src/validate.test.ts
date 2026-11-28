import { formatResult, parseNumber } from './validate'

describe('parseNumber', () => {
  it.each([['5', 5], [' -2.5 ', -2.5], ['1e3', 1000], ['0', 0]])('acepta %j', (input, want) => {
    expect(parseNumber(input)).toBe(want)
  })
  it.each([[''], ['  '], ['abc'], ['1,5'], ['Infinity'], ['NaN']])('rechaza %j', (input) => {
    expect(parseNumber(input)).toBeNull()
  })
})

describe('formatResult', () => {
  it('elimina el ruido de punto flotante', () => {
    expect(formatResult(0.1 + 0.2)).toBe('0.3')
  })
  it('no pierde dígitos en números grandes (15 cifras)', () => {
    expect(formatResult(99999999999999 + 4)).toBe('100000000000003')
    expect(formatResult(99999999999999 * 2)).toBe('199999999999998')
  })
  it('mantiene los enteros', () => {
    expect(formatResult(1024)).toBe('1024')
  })
})
