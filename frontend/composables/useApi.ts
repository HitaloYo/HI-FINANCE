export function useApi() {
  const config = useRuntimeConfig()
  const apiBase = config.public.apiBase || 'http://localhost:8080'

  async function request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    const url = `${apiBase}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`
    const headers = new Headers(options.headers || {})

    if (!(options.body instanceof FormData) && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json')
    }

    const response = await fetch(url, {
      ...options,
      headers
    })

    if (!response.ok) {
      let errorMessage = `Erro HTTP ${response.status}`
      try {
        const errorJson = await response.json()
        if (errorJson && errorJson.error) {
          errorMessage = errorJson.error
        }
      } catch {
        // Fallback caso resposta não seja JSON
      }
      throw new Error(errorMessage)
    }

    if (response.status === 204) {
      return null as unknown as T
    }

    return response.json() as Promise<T>
  }

  function get<T>(endpoint: string) {
    return request<T>(endpoint, { method: 'GET' })
  }

  function post<T>(endpoint: string, data?: any) {
    const isFormData = data instanceof FormData
    return request<T>(endpoint, {
      method: 'POST',
      body: isFormData ? data : JSON.stringify(data)
    })
  }

  function put<T>(endpoint: string, data?: any) {
    const isFormData = data instanceof FormData
    return request<T>(endpoint, {
      method: 'PUT',
      body: isFormData ? data : JSON.stringify(data)
    })
  }

  function patch<T>(endpoint: string, data?: any) {
    return request<T>(endpoint, {
      method: 'PATCH',
      body: data ? JSON.stringify(data) : undefined
    })
  }

  function del<T>(endpoint: string) {
    return request<T>(endpoint, { method: 'DELETE' })
  }

  function getFileUrl(path: string | null | undefined): string {
    if (!path) return ''
    if (path.startsWith('http://') || path.startsWith('https://')) return path
    return `${apiBase}${path.startsWith('/') ? '' : '/'}${path}`
  }

  return {
    apiBase,
    get,
    post,
    put,
    patch,
    del,
    delete: del,
    getFileUrl
  }
}
