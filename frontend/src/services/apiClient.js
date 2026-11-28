const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1';

const getAuthToken = () => {
  try {
    return sessionStorage.getItem('auth_token') || localStorage.getItem('auth_token');
  } catch {
    return null;
  }
};

const AUTH_ENDPOINTS = ['/users/login', '/users/register', '/users/logout'];

/**
 * Fetch-Wrapper mit:
 * - JWT als Bearer-Token im Authorization-Header
 * - zentraler 401-Behandlung (Session abgelaufen → 'auth:expired'-Event)
 * - Error Handling
 * - JSON Parsing
 */
export const apiRequest = async (endpoint, options = {}) => {
  const {
    method = 'GET',
    body = null,
    headers = {},
    ...fetchOptions
  } = options;

  // Headers vorbereiten
  const finalHeaders = {
    'Content-Type': 'application/json',
    ...headers,
  };

  const authToken = getAuthToken();
  if (authToken && !finalHeaders.Authorization && !finalHeaders.authorization) {
    finalHeaders.Authorization = `Bearer ${authToken}`;
  }

  const url = endpoint.startsWith('http')
    ? endpoint
    : `${API_BASE_URL}${endpoint}`;

  try {
    const response = await fetch(url, {
      method,
      headers: finalHeaders,
      body: body ? JSON.stringify(body) : null,
      // Cookies mitsenden (aktuell nicht für Auth genutzt, Auth läuft über den Bearer-Header)
      credentials: 'include',
      ...fetchOptions,
    });

    // Error Handling
    if (!response.ok) {
      let errorMessage = `HTTP ${response.status}`;
      
      try {
        const errorData = await response.json();
        errorMessage = errorData.error || errorData.message || errorMessage;
      } catch {
        // Response war nicht JSON
      }

      // Token abgelaufen/ungültig → lokale Session löschen und App benachrichtigen.
      // Login/Register/Logout ausgenommen (401 dort = falsche Zugangsdaten bzw. egal).
      if (response.status === 401 && !AUTH_ENDPOINTS.some((p) => endpoint.startsWith(p))) {
        // Nur einmal melden, auch wenn mehrere Requests parallel mit 401 scheitern
        const hadSession = localStorage.getItem('user_metadata') !== null;
        localStorage.removeItem('auth_token');
        localStorage.removeItem('user_metadata');
        sessionStorage.removeItem('auth_token');
        if (hadSession) {
          window.dispatchEvent(new CustomEvent('auth:expired', { detail: { message: errorMessage } }));
        }
      }

      const error = new Error(errorMessage);
      error.status = response.status;
      throw error;
    }

    // Leere Response (204 No Content)
    if (response.status === 204) {
      return null;
    }

    // JSON Response
    try {
      const data = await response.json();
      return data;
    } catch {
      // Response war nicht JSON (z.B. 200 OK mit Empty Body)
      return null;
    }
  } catch (error) {
    console.error(`API Request failed: ${method} ${url}`, error);
    throw error;
  }
};

/**
 * Convenience Methods
 */
export const apiGet = (endpoint, options = {}) =>
  apiRequest(endpoint, { method: 'GET', ...options });

export const apiPost = (endpoint, body, options = {}) =>
  apiRequest(endpoint, { method: 'POST', body, ...options });

export const apiPut = (endpoint, body, options = {}) =>
  apiRequest(endpoint, { method: 'PUT', body, ...options });

export const apiDelete = (endpoint, options = {}) =>
  apiRequest(endpoint, { method: 'DELETE', ...options });

export const apiPatch = (endpoint, body, options = {}) =>
  apiRequest(endpoint, { method: 'PATCH', body, ...options });
