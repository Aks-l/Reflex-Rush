// auth-client.js - Complete client-side authentication handler
// Drop this into your frontend project

class AuthClient {
    // API endpoints
    static ENDPOINTS = {
        LOGIN: '/login',
        REFRESH: '/refresh',
        LOGOUT: '/logout'
    };

    // Error codes, must match Go error strings exactly
    static ERRORS = {
        INVALID_CREDENTIALS: 'invalid username or password',
        INVALID_BODY: 'invalid request body',
        SESSION_EXPIRED: 'session token expired',
        REFRESH_TOKEN_EXPIRED: 'refresh token expired',
        INVALID_REFRESH: 'invalid refresh token',
        NO_TOKEN: 'no session token provided'
    };

    constructor(baseURL) {
        this.baseURL = baseURL;
        this.refreshing = null; // Prevent multiple simultaneous refresh calls
    }

    // Store tokens
    setTokens(sessionToken, refreshToken, sessionExpiresAt, refreshExpiresAt) {
        localStorage.setItem('sessionToken', sessionToken);
        localStorage.setItem('refreshToken', refreshToken);
        localStorage.setItem('sessionExpiresAt', sessionExpiresAt);
        localStorage.setItem('refreshExpiresAt', refreshExpiresAt);
    }

    // Get stored tokens
    getSessionToken() {
        return localStorage.getItem('sessionToken');
    }

    getRefreshToken() {
        return localStorage.getItem('refreshToken');
    }

    // Check if session is expired or about to expire
    isSessionExpired() {
        const expiresAt = parseInt(localStorage.getItem('sessionExpiresAt'));
        if (!expiresAt) return true;
        return Date.now() / 1000 > expiresAt - 60; // Refresh 1 minute before expiry
    }

    // Check if refresh token is expired
    isRefreshTokenExpired() {
        const expiresAt = parseInt(localStorage.getItem('refreshExpiresAt'));
        if (!expiresAt) return true;
        return Date.now() / 1000 > expiresAt;
    }

    // Clear all tokens (logout)
    clearTokens() {
        localStorage.removeItem('sessionToken');
        localStorage.removeItem('refreshToken');
        localStorage.removeItem('sessionExpiresAt');
        localStorage.removeItem('refreshExpiresAt');
    }

    // Login
    async login(username, password) {
        const response = await fetch(`${this.baseURL}${AuthClient.ENDPOINTS.LOGIN}`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });

        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Login failed');
        }

        const data = await response.json();
        this.setTokens(
            data.sessionToken,
            data.refreshToken,
            data.sessionExpiresAt,
            data.refreshExpiresAt
        );
        return data;
    }

    // Refresh session token
    async refreshSession() {
        // Prevent multiple simultaneous refresh calls
        if (this.refreshing) {
            return this.refreshing;
        }

        const refreshToken = this.getRefreshToken();
        if (!refreshToken || this.isRefreshTokenExpired()) {
            this.clearTokens();
            throw new Error(AuthClient.ERRORS.REFRESH_TOKEN_EXPIRED);
        }

        this.refreshing = fetch(`${this.baseURL}${AuthClient.ENDPOINTS.REFRESH}`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ refreshToken })
        })
            .then(async response => {
                if (!response.ok) {
                    const error = await response.json();
                    const errorMsg = error.error || 'Refresh failed';
                    if (errorMsg === AuthClient.ERRORS.REFRESH_TOKEN_EXPIRED || 
                        errorMsg === AuthClient.ERRORS.INVALID_REFRESH) {
                        this.clearTokens();
                        throw new Error(AuthClient.ERRORS.REFRESH_TOKEN_EXPIRED);
                    }
                    throw new Error(errorMsg);
                }
                return response.json();
            })
            .then(data => {
                localStorage.setItem('sessionToken', data.sessionToken);
                localStorage.setItem('sessionExpiresAt', data.sessionExpiresAt);
                // Store new refresh token (token rotation)
                localStorage.setItem('refreshToken', data.refreshToken);
                localStorage.setItem('refreshExpiresAt', data.refreshExpiresAt);
                return data;
            })
            .finally(() => {
                this.refreshing = null;
            });

        return this.refreshing;
    }

    // Make authenticated request with automatic token refresh
    async fetch(url, options = {}) {
        // Check if session needs refresh
        if (this.isSessionExpired()) {
            if (this.isRefreshTokenExpired()) {
                this.clearTokens();
                window.location.href = '/login'; // Redirect to login
                throw new Error('Session expired, please login again');
            }
            await this.refreshSession();
        }

        // Add Authorization header
        const headers = {
            ...options.headers,
            'Authorization': this.getSessionToken()
        };

        const response = await fetch(url, { ...options, headers });

        // Handle session expired during request
        if (response.status === 401) {
            const error = await response.json();
            const errorMsg = error.error || '';
            
            if (errorMsg === AuthClient.ERRORS.SESSION_EXPIRED) {
                // Try to refresh and retry the request
                await this.refreshSession();
                headers['Authorization'] = this.getSessionToken();
                return fetch(url, { ...options, headers });
            }
            if (errorMsg === AuthClient.ERRORS.REFRESH_TOKEN_EXPIRED || 
                errorMsg === AuthClient.ERRORS.INVALID_REFRESH) {
                this.clearTokens();
                window.location.href = '/login';
                throw new Error('Session expired, please login again');
            }
        }

        return response;
    }

    // Logout
    async logout() {
        try {
            const refreshToken = this.getRefreshToken();
            await this.fetch(`${this.baseURL}${AuthClient.ENDPOINTS.LOGOUT}`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ refreshToken })
            });
        } finally {
            this.clearTokens();
            window.location.href = '/login';
        }
    }
}

// Usage example:
// const auth = new AuthClient('http://localhost:8080');
// 
// // Login
// await auth.login('username', 'password');
// 
// // Make authenticated requests (automatic refresh handling)
// const response = await auth.fetch('/api/data');
// const data = await response.json();
// 
// // Logout
// await auth.logout();
