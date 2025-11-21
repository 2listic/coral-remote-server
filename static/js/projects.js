// Project Management JavaScript for Coral Remote Server

// Project CRUD operations and management functions

// Create project
async function createProject(projectData) {
    try {
        const response = await api.post('/projects', projectData);
        return response;
    } catch (error) {
        throw error;
    }
}

// Get all projects for current user
async function getProjects() {
    try {
        const response = await api.get('/projects');
        return response;
    } catch (error) {
        throw error;
    }
}

// Get specific project by ID
async function getProject(projectId) {
    try {
        const response = await api.get(`/projects/${projectId}`);
        return response;
    } catch (error) {
        throw error;
    }
}

// Update project
async function updateProject(projectId, projectData) {
    try {
        const response = await api.put(`/projects/${projectId}`, projectData);
        return response;
    } catch (error) {
        throw error;
    }
}

// Delete project
async function deleteProject(projectId) {
    try {
        await api.delete(`/projects/${projectId}`);
    } catch (error) {
        throw error;
    }
}

// Render project card for dashboard
function renderProjectCard(project) {
    const isOwner = project.owner_id === auth.getUser().id;
    
    return `
        <div class="card project-card" onclick="openProject(${project.id})">
            <div class="card-body">
                <h3 class="project-title">${escapeHtml(project.name)}</h3>
                <p class="project-description">
                    ${escapeHtml(truncateText(project.description || 'No description', 120))}
                </p>
                <div class="project-meta">
                    <span class="project-owner">
                        Owner: ${escapeHtml(project.owner ? project.owner.username : 'Unknown')}
                    </span>
                    ${isOwner ? 
                        '<span class="project-badge">Owner</span>' : 
                        '<span class="project-badge shared">Shared</span>'
                    }
                </div>
            </div>
            <div class="card-footer">
                <small class="text-secondary">
                    Updated ${formatDate(project.updated_at)}
                </small>
            </div>
        </div>
    `;
}

// Open project detail page
function openProject(projectId) {
    window.location.href = `/project/${projectId}`;
}

// Show project creation modal
function showCreateProjectModal() {
    const modal = document.createElement('div');
    modal.className = 'modal active';
    modal.innerHTML = `
        <div class="modal-content">
            <div class="modal-header">
                <h3 class="modal-title">Create New Project</h3>
                <button class="modal-close" onclick="this.closest('.modal').remove()">&times;</button>
            </div>
            <div class="modal-body">
                <form id="createProjectForm">
                    <div class="form-group">
                        <label for="projectName" class="form-label">Project Name *</label>
                        <input 
                            type="text" 
                            id="projectName" 
                            name="name" 
                            class="form-input" 
                            placeholder="Enter project name"
                            required
                            maxlength="100"
                        >
                    </div>
                    <div class="form-group">
                        <label for="projectDescription" class="form-label">Description</label>
                        <textarea 
                            id="projectDescription" 
                            name="description" 
                            class="form-input form-textarea" 
                            placeholder="Enter project description (optional)"
                            maxlength="500"
                        ></textarea>
                    </div>
                </form>
            </div>
            <div class="modal-footer">
                <button class="btn btn-outline" onclick="this.closest('.modal').remove()">Cancel</button>
                <button class="btn btn-primary" id="createProjectBtn" onclick="handleCreateProject()">
                    Create Project
                </button>
            </div>
        </div>
    `;

    document.body.appendChild(modal);

    // Focus on name input
    setTimeout(() => {
        document.getElementById('projectName').focus();
    }, 100);

    // Handle form submission
    document.getElementById('createProjectForm').addEventListener('submit', function(e) {
        e.preventDefault();
        handleCreateProject();
    });

    // Handle modal close on background click
    modal.addEventListener('click', function(e) {
        if (e.target === modal) {
            modal.remove();
        }
    });
}

// Handle project creation
async function handleCreateProject() {
    const form = document.getElementById('createProjectForm');
    const errors = validateForm(form);
    
    if (errors.length > 0) {
        displayFormErrors(form, errors);
        return;
    }

    const formData = new FormData(form);
    const projectData = {
        name: formData.get('name'),
        description: formData.get('description') || ''
    };

    try {
        showLoading(document.getElementById('createProjectBtn'), 'Creating...');
        
        const response = await createProject(projectData);
        
        showAlert('Project created successfully!', 'success');
        
        // Close modal
        document.querySelector('.modal').remove();
        
        // Reload projects if on dashboard
        if (window.location.pathname === '/') {
            setTimeout(() => {
                location.reload();
            }, 1000);
        } else {
            // Redirect to project detail
            window.location.href = `/project/${response.id}`;
        }

    } catch (error) {
        handleApiError(error, 'project creation');
    } finally {
        hideLoading(document.getElementById('createProjectBtn'));
    }
}

// Show project edit modal
function showEditProjectModal(project) {
    const modal = document.createElement('div');
    modal.className = 'modal active';
    modal.innerHTML = `
        <div class="modal-content">
            <div class="modal-header">
                <h3 class="modal-title">Edit Project</h3>
                <button class="modal-close" onclick="this.closest('.modal').remove()">&times;</button>
            </div>
            <div class="modal-body">
                <form id="editProjectForm">
                    <div class="form-group">
                        <label for="editProjectName" class="form-label">Project Name *</label>
                        <input 
                            type="text" 
                            id="editProjectName" 
                            name="name" 
                            class="form-input" 
                            value="${escapeHtml(project.name)}"
                            required
                            maxlength="100"
                        >
                    </div>
                    <div class="form-group">
                        <label for="editProjectDescription" class="form-label">Description</label>
                        <textarea 
                            id="editProjectDescription" 
                            name="description" 
                            class="form-input form-textarea" 
                            maxlength="500"
                        >${escapeHtml(project.description || '')}</textarea>
                    </div>
                </form>
            </div>
            <div class="modal-footer">
                <button class="btn btn-outline" onclick="this.closest('.modal').remove()">Cancel</button>
                <button class="btn btn-primary" id="updateProjectBtn" onclick="handleUpdateProject(${project.id})">
                    Update Project
                </button>
            </div>
        </div>
    `;

    document.body.appendChild(modal);

    // Focus on name input
    setTimeout(() => {
        document.getElementById('editProjectName').focus();
    }, 100);

    // Handle form submission
    document.getElementById('editProjectForm').addEventListener('submit', function(e) {
        e.preventDefault();
        handleUpdateProject(project.id);
    });

    // Handle modal close on background click
    modal.addEventListener('click', function(e) {
        if (e.target === modal) {
            modal.remove();
        }
    });
}

// Handle project update
async function handleUpdateProject(projectId) {
    const form = document.getElementById('editProjectForm');
    const errors = validateForm(form);
    
    if (errors.length > 0) {
        displayFormErrors(form, errors);
        return;
    }

    const formData = new FormData(form);
    const projectData = {
        name: formData.get('name'),
        description: formData.get('description') || ''
    };

    try {
        showLoading(document.getElementById('updateProjectBtn'), 'Updating...');
        
        const response = await updateProject(projectId, projectData);
        
        showAlert('Project updated successfully!', 'success');
        
        // Close modal
        document.querySelector('.modal').remove();
        
        // Reload page if on project detail
        if (window.location.pathname.includes('/project/')) {
            setTimeout(() => {
                location.reload();
            }, 1000);
        }

    } catch (error) {
        handleApiError(error, 'project update');
    } finally {
        hideLoading(document.getElementById('updateProjectBtn'));
    }
}

// Confirm project deletion
function confirmDeleteProject(project) {
    confirmAction(
        `Are you sure you want to delete "${project.name}"? This action cannot be undone and will remove all sharing permissions.`,
        async () => {
            try {
                await deleteProject(project.id);
                showAlert('Project deleted successfully!', 'success');
                
                // Redirect to dashboard
                setTimeout(() => {
                    window.location.href = '/';
                }, 1000);
            } catch (error) {
                handleApiError(error, 'project deletion');
            }
        }
    );
}

// Search projects on dashboard
function searchProjects(searchTerm) {
    const projectCards = document.querySelectorAll('.project-card');
    
    projectCards.forEach(card => {
        const title = card.querySelector('.project-title').textContent.toLowerCase();
        const description = card.querySelector('.project-description').textContent.toLowerCase();
        const owner = card.querySelector('.project-owner').textContent.toLowerCase();
        
        if (title.includes(searchTerm) || description.includes(searchTerm) || owner.includes(searchTerm)) {
            card.style.display = 'block';
        } else {
            card.style.display = 'none';
        }
    });
}

// Export functions for global use
window.createProject = createProject;
window.getProjects = getProjects;
window.getProject = getProject;
window.updateProject = updateProject;
window.deleteProject = deleteProject;
window.renderProjectCard = renderProjectCard;
window.openProject = openProject;
window.showCreateProjectModal = showCreateProjectModal;
window.handleCreateProject = handleCreateProject;
window.showEditProjectModal = showEditProjectModal;
window.handleUpdateProject = handleUpdateProject;
window.confirmDeleteProject = confirmDeleteProject;
window.searchProjects = searchProjects;