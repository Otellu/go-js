// Enable debug logging
const DEBUG = true

// Dynamic API URL detection for GitHub Codespaces compatibility
export const getApiUrl = () => {
  const isCodespaces = import.meta.env.VITE_CODESPACES === 'true'
  const domain = import.meta.env.VITE_GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN || 'app.github.dev'
  const codespaceName = import.meta.env.VITE_CODESPACE_NAME
  
  if (DEBUG) {
    console.log('🔍 API URL Detection:', {
      isCodespaces,
      codespaceName,
      domain,
      env: {
        VITE_CODESPACES: import.meta.env.VITE_CODESPACES,
        VITE_CODESPACE_NAME: import.meta.env.VITE_CODESPACE_NAME,
        VITE_GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN: import.meta.env.VITE_GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN,
      }
    })
  }
  
  if (isCodespaces && codespaceName) {
    const url = `https://${codespaceName}-8000.${domain}/api`
    if (DEBUG) console.log('🌐 Using Codespaces URL:', url)
    return url
  }
  
  const url = '/api'
  if (DEBUG) console.log('🏠 Using local proxy URL:', url)
  return url
}

// Fetch wrapper with error handling
export const fetchAPI = async (endpoint, options = {}) => {
  const url = `${getApiUrl()}${endpoint}`
  
  const defaultOptions = {
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
    credentials: 'include',
    ...options,
  }

  if (DEBUG) {
    console.log('📤 API Request:', {
      url,
      method: defaultOptions.method || 'GET',
      headers: defaultOptions.headers,
      credentials: defaultOptions.credentials,
    })
  }

  try {
    const response = await fetch(url, defaultOptions)
    
    if (DEBUG) {
      console.log('📥 API Response:', {
        status: response.status,
        statusText: response.statusText,
        headers: Object.fromEntries(response.headers.entries()),
        ok: response.ok,
      })
    }
    
    if (!response.ok) {
      throw new Error(`API Error: ${response.status} ${response.statusText}`)
    }

    const data = await response.json()
    if (DEBUG) console.log('📦 API Data:', data)
    return data
  } catch (error) {
    console.error('❌ API Request Failed:', error)
    if (DEBUG) {
      console.error('Error details:', {
        message: error.message,
        stack: error.stack,
      })
    }
    throw error
  }
}

// API methods
export const api = {
  // Health check
  health: () => fetchAPI('/health'),
  
  // Get API info
  info: () => fetchAPI('/info'),
  
  // CORS debug endpoint
  corsDebug: () => fetchAPI('/cors-debug'),
  
  // Users endpoints
  users: {
    list: () => fetchAPI('/users'),
    get: (id) => fetchAPI(`/users/${id}`),
    create: (data) => fetchAPI('/users', {
      method: 'POST',
      body: JSON.stringify(data),
    }),
    update: (id, data) => fetchAPI(`/users/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
    delete: (id) => fetchAPI(`/users/${id}`, {
      method: 'DELETE',
    }),
  },
}

export default api