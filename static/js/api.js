// API Utilities for Coral Remote Server Frontend

// API configuration
const API_BASE_URL = window.location.origin + '/api';

// API class for handling HTTP requests
class ApiClient {
    constructor() {
        this.baseURL = API_BASE_URL;
        this.token = localStorage.getItem('jwt_token');
    }

    // Set authentication token
    setToken(token) {
        this.token = token;
        if (token) {
            localStorage.setItem('jwt_token', token);
        } else {
            localStorage.removeItem('jwt_token');
        }
    }

    // Get authentication token
    getToken() {
        return this.token || localStorage.getItem('jwt_token');
    }

    // Make HTTP request with proper headers and error handling
    async request(endpoint, options = {}) {
        const url = `${this.baseURL}${endpoint}`;
        const config = {
            headers: {
                'Content-Type': 'application/json',
                ...options.headers,
            },
            ...options,
        };

        // Add authorization header if token is available
        if (this.getToken()) {
            config.headers.Authorization = `Bearer ${this.getToken()}`;
        }

        try {
            const response = await fetch(url, config);
            const data = await response.json();

            // Handle authentication errors
            if (response.status === 401) {
                this.setToken(null);
                // Only redirect if not already on login page
                if (!window.location.pathname.includes('/login')) {
                    window.location.href = '/login';
                }
                throw new Error('Authentication required');
            }

            // Handle other HTTP errors
            if (!response.ok) {
                throw new Error(data.error || `HTTP error! status: ${response.status}`);
            }

            return data;
        } catch (error) {
            console.error('API request failed:', error);
            throw error;
        }
    }

    // HTTP GET request
    async get(endpoint) {
        return this.request(endpoint, { method: 'GET' });
    }

    // HTTP POST request
    async post(endpoint, data) {
        return this.request(endpoint, {
            method: 'POST',
            body: JSON.stringify(data),
        });
    }

    // HTTP PUT request
    async put(endpoint, data) {
        return this.request(endpoint, {
            method: 'PUT',
            body: JSON.stringify(data),
        });
    }

    // HTTP DELETE request
    async delete(endpoint) {
        return this.request(endpoint, { method: 'DELETE' });
    }
}

// Create global API client instance
const api = new ApiClient();

// Utility functions for common operations

// Show alert message
function showAlert(message, type = 'info') {
    // Remove existing alerts
    const existingAlerts = document.querySelectorAll('.alert');
    existingAlerts.forEach(alert => alert.remove());

    // Create new alert
    const alert = document.createElement('div');
    alert.className = `alert alert-${type}`;
    alert.textContent = message;

    // Insert at the top of the main content
    const main = document.querySelector('main') || document.body;
    main.insertBefore(alert, main.firstChild);

    // Auto-remove after 5 seconds
    setTimeout(() => {
        if (alert.parentNode) {
            alert.remove();
        }
    }, 5000);
}

// Show loading state
function showLoading(element, text = 'Loading...') {
    const originalContent = element.innerHTML;
    element.innerHTML = `<span class="loading"></span> ${text}`;
    element.disabled = true;
    element.dataset.originalContent = originalContent;
}

// Hide loading state
function hideLoading(element) {
    if (element.dataset.originalContent) {
        element.innerHTML = element.dataset.originalContent;
        delete element.dataset.originalContent;
    }
    element.disabled = false;
}

// Format date for display
function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString('en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

// Truncate text with ellipsis
function truncateText(text, maxLength = 100) {
    if (text.length <= maxLength) return text;
    return text.substring(0, maxLength) + '...';
}

// Escape HTML to prevent XSS
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Debounce function for search inputs
function debounce(func, wait) {
    let timeout;
    return function executedFunction(...args) {
        const later = () => {
            clearTimeout(timeout);
            func(...args);
        };
        clearTimeout(timeout);
        timeout = setTimeout(later, wait);
    };
}

// Confirm action with modal
function confirmAction(message, onConfirm) {
    const modal = document.createElement('div');
    modal.className = 'modal active';
    modal.innerHTML = `
        <div class="modal-content">
            <div class="modal-header">
                <h3 class="modal-title">Confirm Action</h3>
                <button class="modal-close" onclick="this.closest('.modal').remove()">&times;</button>
            </div>
            <div class="modal-body">
                <p>${escapeHtml(message)}</p>
            </div>
            <div class="modal-footer">
                <button class="btn btn-outline" onclick="this.closest('.modal').remove()">Cancel</button>
                <button class="btn btn-danger" id="confirmBtn">Confirm</button>
            </div>
        </div>
    `;

    document.body.appendChild(modal);

    // Handle confirm button click
    const confirmBtn = modal.querySelector('#confirmBtn');
    confirmBtn.addEventListener('click', () => {
        modal.remove();
        onConfirm();
    });

    // Handle modal close on background click
    modal.addEventListener('click', (e) => {
        if (e.target === modal) {
            modal.remove();
        }
    });
}

// Form validation
function validateForm(formElement) {
    const errors = [];
    const inputs = formElement.querySelectorAll('input[required], textarea[required], select[required]');

    inputs.forEach(input => {
        const value = input.value.trim();
        const label = input.previousElementSibling?.textContent || input.name;

        // Check if required field is empty
        if (!value) {
            errors.push(`${label} is required`);
            input.classList.add('error');
        } else {
            input.classList.remove('error');
        }

        // Email validation
        if (input.type === 'email' && value) {
            const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
            if (!emailRegex.test(value)) {
                errors.push('Please enter a valid email address');
                input.classList.add('error');
            }
        }

        // Password length validation
        if (input.type === 'password' && value && value.length < 6) {
            errors.push('Password must be at least 6 characters long');
            input.classList.add('error');
        }
    });

    return errors;
}

// Clear form validation errors
function clearFormErrors(formElement) {
    const inputs = formElement.querySelectorAll('.error');
    inputs.forEach(input => input.classList.remove('error'));

    const errorMessages = formElement.querySelectorAll('.form-error');
    errorMessages.forEach(error => error.remove());
}

// Display form validation errors
function displayFormErrors(formElement, errors) {
    clearFormErrors(formElement);

    errors.forEach(error => {
        const errorElement = document.createElement('div');
        errorElement.className = 'form-error';
        errorElement.textContent = error;
        
        // Find the first input with error and add error message after it
        const firstErrorInput = formElement.querySelector('.error');
        if (firstErrorInput) {
            firstErrorInput.parentNode.insertBefore(errorElement, firstErrorInput.nextSibling);
        } else {
            formElement.appendChild(errorElement);
        }
    });
}

// Handle API errors consistently
function handleApiError(error, context = 'operation') {
    console.error(`API error during ${context}:`, error);
    
    if (error.message.includes('Authentication required')) {
        // Redirect to login page
        window.location.href = '/login';
        return;
    }

    if (error.message.includes('Network') || error.message.includes('fetch')) {
        showAlert('Network error. Please check your connection and try again.', 'error');
    } else {
        showAlert(error.message || `An error occurred during ${context}.`, 'error');
    }
}

// Initialize page with common functionality
function initializePage() {
    // Set up user menu dropdown
    const userAvatar = document.querySelector('.user-avatar');
    const dropdown = document.querySelector('.dropdown');
    
    if (userAvatar && dropdown) {
        userAvatar.addEventListener('click', (e) => {
            e.stopPropagation();
            dropdown.classList.toggle('active');
        });

        // Close dropdown when clicking outside
        document.addEventListener('click', () => {
            dropdown.classList.remove('active');
        });

        dropdown.addEventListener('click', (e) => {
            e.stopPropagation();
        });
    }

    // Set up mobile menu toggle
    const mobileMenuToggle = document.querySelector('.mobile-menu-toggle');
    const mobileMenu = document.querySelector('.mobile-menu');
    
    if (mobileMenuToggle && mobileMenu) {
        mobileMenuToggle.addEventListener('click', () => {
            mobileMenu.classList.toggle('active');
        });
    }
}

// Export for use in other modules
window.api = api;
window.showAlert = showAlert;
window.showLoading = showLoading;
window.hideLoading = hideLoading;
window.formatDate = formatDate;
window.truncateText = truncateText;
window.escapeHtml = escapeHtml;
window.debounce = debounce;
window.confirmAction = confirmAction;
window.validateForm = validateForm;
window.clearFormErrors = clearFormErrors;
window.displayFormErrors = displayFormErrors;
window.handleApiError = handleApiError;
window.initializePage = initializePage;

// Initialize page when DOM is loaded
document.addEventListener('DOMContentLoaded', initializePage);