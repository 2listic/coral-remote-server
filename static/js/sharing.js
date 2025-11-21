// Project Sharing JavaScript for Coral Remote Server

// Sharing functionality and user management

// Share project with user
async function shareProject(projectId, userId, permissionLevel) {
    try {
        const response = await api.post(`/projects/${projectId}/share`, {
            user_id: userId,
            permission_level: permissionLevel
        });
        return response;
    } catch (error) {
        throw error;
    }
}

// Update user permission for project
async function updateProjectPermission(projectId, userId, permissionLevel) {
    try {
        const response = await api.put(`/projects/${projectId}/share/${userId}`, {
            permission_level: permissionLevel
        });
        return response;
    } catch (error) {
        throw error;
    }
}

// Remove user from project
async function removeUserFromProject(projectId, userId) {
    try {
        await api.delete(`/projects/${projectId}/share/${userId}`);
    } catch (error) {
        throw error;
    }
}

// Get project shares
async function getProjectShares(projectId) {
    try {
        const response = await api.get(`/projects/${projectId}/shares`);
        return response;
    } catch (error) {
        throw error;
    }
}

// Search users for sharing
async function searchUsers(query) {
    try {
        const response = await api.get(`/users/search?q=${encodeURIComponent(query)}`);
        return response;
    } catch (error) {
        throw error;
    }
}

// Show share project modal
function showShareProjectModal(projectId) {
    const modal = document.createElement('div');
    modal.className = 'modal active';
    modal.innerHTML = `
        <div class="modal-content">
            <div class="modal-header">
                <h3 class="modal-title">Share Project</h3>
                <button class="modal-close" onclick="this.closest('.modal').remove()">&times;</button>
            </div>
            <div class="modal-body">
                <form id="shareForm">
                    <div class="form-group">
                        <label for="userSearch" class="form-label">Search Users</label>
                        <input 
                            type="text" 
                            id="userSearch" 
                            class="form-input" 
                            placeholder="Type username or email to search..."
                            onkeyup="handleUserSearch(${projectId})"
                        >
                        <div id="userSearchResults" class="user-search-results hidden"></div>
                    </div>
                    <div class="form-group">
                        <label for="permissionLevel" class="form-label">Permission Level</label>
                        <select id="permissionLevel" name="permission_level" class="form-input form-select">
                            <option value="read">Read Only</option>
                            <option value="write">Read & Write</option>
                        </select>
                    </div>
                    <div class="form-group">
                        <label class="form-label">Selected User:</label>
                        <div id="selectedUser" class="text-secondary">No user selected</div>
                    </div>
                </form>
            </div>
            <div class="modal-footer">
                <button class="btn btn-outline" onclick="this.closest('.modal').remove()">Cancel</button>
                <button class="btn btn-primary" id="shareBtn" onclick="handleShareProject(${projectId})" disabled>
                    Share Project
                </button>
            </div>
        </div>
    `;

    document.body.appendChild(modal);

    // Focus on search input
    setTimeout(() => {
        document.getElementById('userSearch').focus();
    }, 100);

    // Handle modal close on background click
    modal.addEventListener('click', function(e) {
        if (e.target === modal) {
            modal.remove();
        }
    });
}

// Handle user search with debouncing
let searchTimeout;
function handleUserSearch(projectId) {
    clearTimeout(searchTimeout);
    const query = document.getElementById('userSearch').value.trim();
    
    searchTimeout = setTimeout(async () => {
        if (query.length < 2) {
            document.getElementById('userSearchResults').classList.add('hidden');
            return;
        }

        try {
            const response = await searchUsers(query);
            displayUserSearchResults(response.users, projectId);
        } catch (error) {
            handleApiError(error, 'searching users');
        }
    }, 300);
}

// Display user search results
function displayUserSearchResults(users, projectId) {
    const resultsContainer = document.getElementById('userSearchResults');
    const currentUser = auth.getUser();

    if (users.length === 0) {
        resultsContainer.innerHTML = '<div class="p-3 text-secondary">No users found</div>';
        resultsContainer.classList.remove('hidden');
        return;
    }

    // Filter out current user
    const filteredUsers = users.filter(user => user.id !== currentUser.id);

    if (filteredUsers.length === 0) {
        resultsContainer.innerHTML = '<div class="p-3 text-secondary">No other users found</div>';
        resultsContainer.classList.remove('hidden');
        return;
    }

    resultsContainer.innerHTML = filteredUsers.map(user => `
        <div class="user-search-item" onclick="selectUserForSharing(${user.id}, '${escapeHtml(user.username)}', '${escapeHtml(user.email)}')">
            <div class="font-medium">${escapeHtml(user.username)}</div>
            <div class="text-sm text-secondary">${escapeHtml(user.email)}</div>
        </div>
    `).join('');

    resultsContainer.classList.remove('hidden');
}

// Select user for sharing
function selectUserForSharing(userId, username, email) {
    window.selectedUserId = userId;
    document.getElementById('selectedUser').innerHTML = `
        <div class="p-2 border rounded">
            <div class="font-medium">${username}</div>
            <div class="text-sm text-secondary">${email}</div>
        </div>
    `;
    document.getElementById('userSearchResults').classList.add('hidden');
    document.getElementById('userSearch').value = '';
    document.getElementById('shareBtn').disabled = false;
}

// Handle project sharing
async function handleShareProject(projectId) {
    if (!window.selectedUserId) {
        showAlert('Please select a user to share with', 'error');
        return;
    }

    const permissionLevel = document.getElementById('permissionLevel').value;

    try {
        showLoading(document.getElementById('shareBtn'), 'Sharing...');
        
        await shareProject(projectId, window.selectedUserId, permissionLevel);
        
        showAlert('Project shared successfully!', 'success');
        
        // Close modal
        document.querySelector('.modal').remove();
        
        // Reload shared users if on project page
        if (window.location.pathname.includes('/project/')) {
            setTimeout(() => {
                location.reload();
            }, 1000);
        }

    } catch (error) {
        handleApiError(error, 'sharing project');
    } finally {
        hideLoading(document.getElementById('shareBtn'));
    }
}

// Show update permission modal
function showUpdatePermissionModal(projectId, userId, currentPermission, username) {
    const newPermission = currentPermission === 'read' ? 'write' : 'read';
    
    confirmAction(
        `Change ${username}'s permission from ${currentPermission} to ${newPermission}?`,
        async () => {
            try {
                await updateProjectPermission(projectId, userId, newPermission);
                showAlert('Permission updated successfully!', 'success');
                
                // Reload shared users if on project page
                if (window.location.pathname.includes('/project/')) {
                    setTimeout(() => {
                        location.reload();
                    }, 1000);
                }
            } catch (error) {
                handleApiError(error, 'updating permission');
            }
        }
    );
}

// Confirm remove user from project
function confirmRemoveUser(projectId, userId, username) {
    confirmAction(
        `Are you sure you want to remove ${username} from this project?`,
        async () => {
            try {
                await removeUserFromProject(projectId, userId);
                showAlert('User removed successfully!', 'success');
                
                // Reload shared users if on project page
                if (window.location.pathname.includes('/project/')) {
                    setTimeout(() => {
                        location.reload();
                    }, 1000);
                }
            } catch (error) {
                handleApiError(error, 'removing user');
            }
        }
    );
}

// Render shared users list
function renderSharedUsers(users) {
    if (users.length === 0) {
        return `
            <div class="empty-state">
                <div class="empty-state-icon">👥</div>
                <h3 class="empty-state-title">No shared users</h3>
                <p class="empty-state-text">Share this project with team members to collaborate.</p>
            </div>
        `;
    }

    return users.map(user => `
        <div class="flex justify-between items-center p-3 border rounded mb-2">
            <div>
                <div class="font-medium">${escapeHtml(user.username)}</div>
                <div class="text-sm text-secondary">${escapeHtml(user.email)}</div>
                <div class="mt-1">
                    <span class="permission-badge permission-${user.permission_level}">
                        ${user.permission_level === 'write' ? 'Read & Write' : 'Read Only'}
                    </span>
                </div>
            </div>
            <div class="flex gap-2">
                <button class="btn btn-sm btn-outline" onclick="showUpdatePermissionModal(window.currentProjectId, ${user.user_id}, '${user.permission_level}', '${escapeHtml(user.username)}')">
                    Change Permission
                </button>
                <button class="btn btn-sm btn-danger" onclick="confirmRemoveUser(window.currentProjectId, ${user.user_id}, '${escapeHtml(user.username)}')">
                    Remove
                </button>
            </div>
        </div>
    `).join('');
}

// Initialize sharing functionality
function initializeSharing(projectId) {
    window.currentProjectId = projectId;
    
    // Load shared users
    loadSharedUsers(projectId);
}

// Load shared users for project
async function loadSharedUsers(projectId) {
    try {
        const response = await getProjectShares(projectId);
        const container = document.getElementById('sharedUsersContainer');
        
        if (container) {
            container.innerHTML = renderSharedUsers(response.shared_users || []);
        }
    } catch (error) {
        handleApiError(error, 'loading shared users');
    }
}

// Export functions for global use
window.shareProject = shareProject;
window.updateProjectPermission = updateProjectPermission;
window.removeUserFromProject = removeUserFromProject;
window.getProjectShares = getProjectShares;
window.searchUsers = searchUsers;
window.showShareModal = showShareProjectModal;
window.handleUserSearch = handleUserSearch;
window.selectUserForSharing = selectUserForSharing;
window.handleShareProject = handleShareProject;
window.showUpdatePermissionModal = showUpdatePermissionModal;
window.confirmRemoveUser = confirmRemoveUser;
window.renderSharedUsers = renderSharedUsers;
window.initializeSharing = initializeSharing;
window.loadSharedUsers = loadSharedUsers;