// Dynamic API URL configuration for Codespaces compatibility
const getApiUrl = () => {
  // Check if we're in GitHub Codespaces
  if (typeof window !== 'undefined' && window.location.hostname.includes('github.dev')) {
    // In Codespaces, construct the URL with the port
    const hostname = window.location.hostname;
    const baseUrl = hostname.replace('-5173', '-8000'); // Replace frontend port with backend port
    return `https://${baseUrl}`;
  }
  
  // Check for environment variable (Vite)
  if (import.meta.env?.VITE_API_URL) {
    return import.meta.env.VITE_API_URL;
  }
  
  // Default to localhost for local development
  return 'http://localhost:8000';
};

export const API_URL = getApiUrl();

// Check if we're in Codespaces
export const isCodespaces = typeof window !== 'undefined' && 
  (window.location.hostname.includes('github.dev') || 
   window.location.hostname.includes('app.github.dev'));

// Helper function to make API calls
export const fetchAPI = async (endpoint, options = {}) => {
  const url = `${API_URL}/api${endpoint}`;
  
  const defaultOptions = {
    headers: {
      'Content-Type': 'application/json',
    },
    // In Codespaces, omit credentials due to CORS wildcard origin
    // In local/production, include credentials for cookies/auth
    credentials: isCodespaces ? 'omit' : 'include',
  };

  // Add auth token if available
  const token = localStorage.getItem('token');
  if (token) {
    defaultOptions.headers.Authorization = `Bearer ${token}`;
  }

  const response = await fetch(url, {
    ...defaultOptions,
    ...options,
    headers: {
      ...defaultOptions.headers,
      ...options.headers,
    },
  });

  if (!response.ok) {
    const error = await response.json().catch(() => ({ message: 'Request failed' }));
    throw new Error(error.message || `HTTP error! status: ${response.status}`);
  }

  return response.json();
};

export default API_URL;