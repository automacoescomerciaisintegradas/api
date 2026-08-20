/**
 * API iau2 - Authentication & Session Management
 * Handles login, logout, and token-based requests.
 */

const API_URL = ''; // Proxied locally

/**
 * Get the stored token from localStorage
 */
function getToken() {
    return localStorage.getItem('token') || localStorage.getItem('authToken');
}

/**
 * Set the token in localStorage
 */
function setToken(token) {
    localStorage.setItem('authToken', token);
    localStorage.setItem('token', token);
}

/**
 * Clear session and redirect to login
 */
function logout() {
    localStorage.removeItem('token');
    localStorage.removeItem('authToken');
    localStorage.removeItem('user');
    window.location.href = '/login';
}

/**
 * Perform a fetch with the authorization header
 */
async function authorizedFetch(url, options = {}) {
    const token = getToken();
    const headers = {
        'Content-Type': 'application/json',
        'x-admin-password': 'iau2-api-admin', // Legacy compatibility
        ...options.headers
    };

    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }

    const response = await fetch(url, { ...options, headers });

    if (response.status === 401) {
        console.warn('Sessão expirada ou não autorizada (401). Redirecionando...');
        // Only redirect if not on login page
        if (!window.location.pathname.includes('/login')) {
            logout();
        }
    }

    return response;
}

/**
 * Get current user profile from the legacy backend
 */
async function getCurrentUser() {
    try {
        const response = await authorizedFetch('/v1/subscription/me');
        if (!response.ok) {
            throw new Error('Erro ao obter usuário');
        }
        return await response.json();
    } catch (error) {
        console.error('Falha em getCurrentUser:', error);
        throw error;
    }
}

/**
 * Sync current user data to localStorage
 */
async function syncCurrentUser() {
    try {
        const userData = await getCurrentUser();
        if (userData && userData.user) {
            localStorage.setItem('user', JSON.stringify(userData.user));
            // Update UI if user-name element exists
            const nameEl = document.getElementById('user-name');
            if (nameEl) nameEl.textContent = userData.user.name || 'Admin';
        }
        return userData;
    } catch (error) {
        console.error('Falha ao sincronizar perfil do usuário:', error);
        // Error line 197 as seen in user report (approximate match)
        return null;
    }
}

// Initial session check
if (getToken() && !window.location.pathname.includes('/login')) {
    syncCurrentUser();
} else if (getToken() && window.location.pathname.includes('/login')) {
    // If already logged in and on login page, redirect to manager
    window.location.href = '/manager';
}

// ... initial session check ...

/**
 * Handle Login Form
 */
document.addEventListener('DOMContentLoaded', () => {
    const loginForm = document.getElementById('login-form');
    if (loginForm) {
        loginForm.addEventListener('submit', async (e) => {
            e.preventDefault();
            const email = document.getElementById('email').value;
            const password = document.getElementById('password').value;
            const btn = document.getElementById('login-btn');

            if (btn) {
                btn.disabled = true;
                btn.innerHTML = '<i class="fas fa-spinner fa-spin"></i> Entrando...';
            }

            try {
                const response = await fetch('/v1/auth/login', {
                    method: 'POST',
                    headers: { 
                        'Content-Type': 'application/json',
                        'x-admin-password': 'iau2-api-admin'
                    },
                    body: JSON.stringify({ email, password })
                });

                const data = await response.json();

                if (response.ok && data.token) {
                    setToken(data.token);
                    await syncCurrentUser();
                    window.redirectBasedOnSubscription();
                } else {
                    alert(data.message || 'Credenciais inválidas');
                }
            } catch (error) {
                console.error('Erro no login:', error);
                alert('Falha na conexão com o servidor');
            } finally {
                if (btn) {
                    btn.disabled = false;
                    btn.innerHTML = '<i class="fas fa-sign-in-alt"></i> Entrar';
                }
            }
        });
    }
});

/**
 * Redirect user based on their subscription status
 */
window.redirectBasedOnSubscription = async function() {
    try {
        const user = JSON.parse(localStorage.getItem('user') || '{}');
        if (!user || !user.email) {
            await syncCurrentUser();
        }

        // Logic to redirect based on plan or status
        // For now, redirect to manager
        window.location.href = '/manager';
    } catch (e) {
        window.location.href = '/manager';
    }
};

/**
 * Export functions to global scope
 */
window.authorizedFetch = authorizedFetch;
window.getCurrentUser = getCurrentUser;
window.syncCurrentUser = syncCurrentUser;
window.logout = logout;
window.getToken = getToken;
window.setToken = setToken;
