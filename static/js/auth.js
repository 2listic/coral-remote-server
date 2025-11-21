// Authentication Management for Coral Remote Server

// Authentication state management
class AuthManager {
    constructor() {
        this.user = null;
        this.token = localStorage.getItem('jwt_token');
        this.listeners = [];
    }

    // Add event listener for auth state changes
    addListener(callback) {
        this.listeners.push(callback);
    }

    // Remove event listener
    removeListener(callback) {
        this.listeners = this.listeners.filter(listener => listener !== callback);
    }

    // Notify all listeners of auth state change
    notifyListeners() {
        this.listeners.forEach(callback => callback(this.user, this.token));
    }

    // Set authentication token and user data
    setAuth(token, user) {
        this.token = token;
        this.user = user;
        
        if (token) {
            localStorage.setItem('jwt_token', token);
            localStorage.setItem('user_data', JSON.stringify(user));
        } else {
            localStorage.removeItem('jwt_token');
            localStorage.removeItem('user_data');
        }

        // Update API client token
        if (window.api) {
            window.api.setToken(token);
        }

        this.notifyListeners();
    }

    // Clear authentication (logout)
    clearAuth() {
        this.setAuth(null, null);
    }

    // Get current user
    getUser() {
        if (!this.user && this.token) {
            // Try to restore user from localStorage
            const userData = localStorage.getItem('user_data');
            if (userData) {
                try {
                    this.user = JSON.parse(userData);
                } catch (e) {
                    console.error('Failed to parse user data from localStorage');
                }
            }
        }
        return this.user;
    }

    // Check if user is authenticated
    isAuthenticated() {
        return !!this.token;
    }

    // Get user initials for avatar
    getUserInitials() {
        const user = this.getUser();
        if (!user) return '?';
        
        const names = user.username.split(' ');
        if (names.length >= 2) {
            return names[0][0].toUpperCase() + names[names.length - 1][0].toUpperCase();
        }
        return user.username.substring(0, 2).toUpperCase();
    }

    // Redirect to login if not authenticated
    requireAuth() {
        if (!this.isAuthenticated() || !this.getUser()) {
            // Clear any invalid token data
            this.clearAuth();
            window.location.href = '/login';
            return false;
        }
        return true;
    }

    // Redirect to dashboard if already authenticated
    requireGuest() {
        if (this.isAuthenticated()) {
            window.location.href = '/';
            return false;
        }
        return true;
    }
}

// Create global auth manager instance
const auth = new AuthManager();

// User registration
async function register(username, email, password) {
    try {
        showLoading(document.querySelector('#registerBtn'), 'Creating account...');
        
        const response = await api.post('/users/register', {
            username,
            email,
            password
        });

        // Set authentication state
        auth.setAuth(response.token, response.user);
        
        showAlert('Account created successfully!', 'success');
        
        // Redirect to dashboard after a short delay
        setTimeout(() => {
            window.location.href = '/';
        }, 1000);

    } catch (error) {
        handleApiError(error, 'registration');
    } finally {
        hideLoading(document.querySelector('#registerBtn'));
    }
}

// User login
async function login(username, password) {
    try {
        showLoading(document.querySelector('#loginBtn'), 'Signing in...');
        
        const response = await api.post('/users/login', {
            username,
            password
        });

        // Set authentication state
        console.log('Login successful, setting auth:', response);
        auth.setAuth(response.token, response.user);
        
        showAlert('Login successful!', 'success');
        
        // Redirect to dashboard after a short delay
        setTimeout(() => {
            console.log('Redirecting to dashboard...');
            window.location.href = '/';
        }, 1000);

    } catch (error) {
        handleApiError(error, 'login');
    } finally {
        hideLoading(document.querySelector('#loginBtn'));
    }
}

// User logout
async function logout() {
    try {
        // Clear authentication state
        auth.clearAuth();
        
        showAlert('Logged out successfully', 'success');
        
        // Redirect to login page
        window.location.href = '/login';

    } catch (error) {
        handleApiError(error, 'logout');
    }
}

// Update user profile
async function updateProfile(username, email) {
    try {
        showLoading(document.querySelector('#updateProfileBtn'), 'Updating profile...');
        
        const response = await api.put('/users/profile', {
            username,
            email
        });

        // Update user data in auth manager
        auth.setAuth(auth.token, response);

        showAlert('Profile updated successfully!', 'success');

    } catch (error) {
        handleApiError(error, 'profile update');
    } finally {
        hideLoading(document.querySelector('#updateProfileBtn'));
    }
}

// Load user profile data
async function loadProfile() {
    try {
        const response = await api.get('/users/profile');
        
        // Update form fields
        const usernameInput = document.querySelector('#username');
        const emailInput = document.querySelector('#email');
        
        if (usernameInput) usernameInput.value = response.username;
        if (emailInput) emailInput.value = response.email;

        // Update user data in auth manager
        auth.setAuth(auth.token, response);

    } catch (error) {
        handleApiError(error, 'loading profile');
    }
}

// Handle registration form submission
function handleRegisterForm(event) {
    event.preventDefault();
    
    const form = event.target;
    const errors = validateForm(form);
    
    if (errors.length > 0) {
        displayFormErrors(form, errors);
        return;
    }

    const formData = new FormData(form);
    const username = formData.get('username');
    const email = formData.get('email');
    const password = formData.get('password');
    const confirmPassword = formData.get('confirmPassword');

    // Check if passwords match
    if (password !== confirmPassword) {
        displayFormErrors(form, ['Passwords do not match']);
        return;
    }

    register(username, email, password);
}

// Handle login form submission
function handleLoginForm(event) {
    event.preventDefault();
    
    const form = event.target;
    const errors = validateForm(form);
    
    if (errors.length > 0) {
        displayFormErrors(form, errors);
        return;
    }

    const formData = new FormData(form);
    const username = formData.get('username');
    const password = formData.get('password');

    login(username, password);
}

// Handle profile update form submission
function handleProfileForm(event) {
    event.preventDefault();
    
    const form = event.target;
    const errors = validateForm(form);
    
    if (errors.length > 0) {
        displayFormErrors(form, errors);
        return;
    }

    const formData = new FormData(form);
    const username = formData.get('username');
    const email = formData.get('email');

    updateProfile(username, email);
}

// Update UI based on authentication state
function updateAuthUI(user, token) {
    // Update user avatar
    const userAvatar = document.querySelector('.user-avatar');
    if (userAvatar) {
        if (user) {
            userAvatar.textContent = auth.getUserInitials();
            userAvatar.style.display = 'flex';
        } else {
            userAvatar.style.display = 'none';
        }
    }

    // Update navigation links
    const authLinks = document.querySelectorAll('.auth-link');
    const guestLinks = document.querySelectorAll('.guest-link');
    
    if (token && user) {
        // Show authenticated user links
        authLinks.forEach(link => link.style.display = 'block');
        guestLinks.forEach(link => link.style.display = 'none');
    } else {
        // Show guest links
        authLinks.forEach(link => link.style.display = 'none');
        guestLinks.forEach(link => link.style.display = 'block');
    }

    // Update user info in dropdown
    const userInfo = document.querySelector('.user-info');
    if (userInfo && user) {
        userInfo.innerHTML = `
            <div class="user-name">${escapeHtml(user.username)}</div>
            <div class="user-email">${escapeHtml(user.email)}</div>
        `;
    }
}

// Initialize authentication on page load
function initializeAuth() {
    // Add auth state listener
    auth.addListener(updateAuthUI);

    // Initialize auth state
    updateAuthUI(auth.getUser(), auth.token);

    // Set up form handlers if they exist
    const registerForm = document.querySelector('#registerForm');
    if (registerForm) {
        registerForm.addEventListener('submit', handleRegisterForm);
    }

    const loginForm = document.querySelector('#loginForm');
    if (loginForm) {
        loginForm.addEventListener('submit', handleLoginForm);
    }

    const profileForm = document.querySelector('#profileForm');
    if (profileForm) {
        profileForm.addEventListener('submit', handleProfileForm);
    }

    // Set up logout button
    const logoutBtn = document.querySelector('#logoutBtn');
    if (logoutBtn) {
        logoutBtn.addEventListener('click', logout);
    }

    // Load profile data if on profile page
    if (window.location.pathname === '/profile') {
        loadProfile();
    }
}

// Export for use in other modules
window.auth = auth;
window.register = register;
window.login = login;
window.logout = logout;
window.updateProfile = updateProfile;
window.loadProfile = loadProfile;
window.handleRegisterForm = handleRegisterForm;
window.handleLoginForm = handleLoginForm;
window.handleProfileForm = handleProfileForm;
window.initializeAuth = initializeAuth;

// Initialize authentication when DOM is loaded
document.addEventListener('DOMContentLoaded', initializeAuth);