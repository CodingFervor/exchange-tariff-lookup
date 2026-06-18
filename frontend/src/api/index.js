import axios from 'axios'

// API base: dev uses Vite proxy (/api → :8080); prod uses same-origin /api.
const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE || '/api/v1',
  timeout: 12000,
})

export async function getLatestRates(base, symbols) {
  const params = { base }
  if (symbols) params.symbols = symbols
  const { data } = await http.get('/rates/latest', { params })
  return data
}

export async function convertCurrency(from, to, amount) {
  const { data } = await http.get('/rates/convert', { params: { from, to, amount } })
  return data
}

export async function getCurrencies() {
  const { data } = await http.get('/rates/currencies')
  return data.currencies
}

export async function getRateHistory(base, symbols, start, end) {
  const { data } = await http.get('/rates/history', { params: { base, symbols, start, end } })
  return data
}

export async function searchHscodes(q) {
  const { data } = await http.get('/tariff/hscodes', { params: { q } })
  return data
}

export async function calculateTariff(payload) {
  const { data } = await http.post('/tariff/calculate', payload)
  return data
}
