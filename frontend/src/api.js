export async function requestJSON(path, options) {
  const response = await fetch(path, { signal: AbortSignal.timeout(5000), ...options })
  const data = await response.json()
  if (!response.ok) {
    throw new Error(data?.error || '请求失败')
  }
  return data
}
