// API Base URL
const API_BASE = '/api';

// Global variables
let currentPage = 1;
let currentFilters = {};
let categories = [];

// Initialize the application
document.addEventListener('DOMContentLoaded', function() {
    setupNavigation();
    loadDashboard();
    loadCategories();
    setupEventListeners();
});

// Setup navigation
function setupNavigation() {
    document.querySelectorAll('.sidebar .nav-link').forEach(link => {
        link.addEventListener('click', function(e) {
            e.preventDefault();
            
            // Update active link
            document.querySelectorAll('.sidebar .nav-link').forEach(l => l.classList.remove('active'));
            this.classList.add('active');
            
            // Show corresponding section
            const section = this.dataset.section;
            showSection(section);
        });
    });
}

// Show specific section
function showSection(sectionName) {
    document.querySelectorAll('.section').forEach(section => {
        section.classList.add('d-none');
    });
    
    const targetSection = document.getElementById(`${sectionName}-section`);
    if (targetSection) {
        targetSection.classList.remove('d-none');
        
        // Load data for the section
        switch(sectionName) {
            case 'dashboard':
                loadDashboard();
                break;
            case 'products':
                loadProducts();
                break;
            case 'categories':
                loadCategoriesTable();
                break;
            case 'low-stock':
                loadLowStockProducts();
                break;
        }
    }
}

// Setup event listeners
function setupEventListeners() {
    // Search on Enter key
    document.getElementById('search-products').addEventListener('keypress', function(e) {
        if (e.key === 'Enter') {
            loadProducts();
        }
    });
    
    // Stock threshold change
    document.getElementById('stock-threshold').addEventListener('change', function() {
        loadLowStockProducts();
    });
}

// API Helper functions
async function apiCall(endpoint, options = {}) {
    try {
        const response = await fetch(`${API_BASE}${endpoint}`, {
            headers: {
                'Content-Type': 'application/json',
                ...options.headers
            },
            ...options
        });
        
        const data = await response.json();
        
        if (!response.ok) {
            throw new Error(data.message || 'API request failed');
        }
        
        return data;
    } catch (error) {
        console.error('API Error:', error);
        showAlert('error', error.message);
        throw error;
    }
}

// Dashboard functions
async function loadDashboard() {
    try {
        const [productsResponse, categoriesResponse, lowStockResponse] = await Promise.all([
            apiCall('/products?limit=1'),
            apiCall('/categories'),
            apiCall('/products/low-stock?threshold=10')
        ]);
        
        // Update dashboard stats
        document.getElementById('total-products').textContent = productsResponse.data.total || 0;
        document.getElementById('total-categories').textContent = categoriesResponse.data.length || 0;
        document.getElementById('low-stock-count').textContent = lowStockResponse.data.count || 0;
        
        // Calculate total value (simplified - would need all products)
        document.getElementById('total-value').textContent = 'R$ 0,00';
        
    } catch (error) {
        console.error('Failed to load dashboard:', error);
    }
}

// Product functions
async function loadProducts(page = 1) {
    currentPage = page;
    
    try {
        const filters = {
            page: page,
            limit: 20,
            category_id: document.getElementById('category-filter').value,
            min_price: document.getElementById('min-price').value,
            max_price: document.getElementById('max-price').value,
            search: document.getElementById('search-products').value
        };
        
        // Remove empty filters
        Object.keys(filters).forEach(key => {
            if (!filters[key]) delete filters[key];
        });
        
        currentFilters = filters;
        
        const queryString = new URLSearchParams(filters).toString();
        const response = await apiCall(`/products?${queryString}`);
        
        renderProductsTable(response.data.products);
        renderPagination('products-pagination', response.data);
        
    } catch (error) {
        document.getElementById('products-table-body').innerHTML = 
            '<tr><td colspan="7" class="text-center text-danger">Erro ao carregar produtos</td></tr>';
    }
}

function renderProductsTable(products) {
    const tbody = document.getElementById('products-table-body');
    
    if (!products || products.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7" class="text-center">Nenhum produto encontrado</td></tr>';
        return;
    }
    
    tbody.innerHTML = products.map(product => `
        <tr>
            <td>${product.id}</td>
            <td>${product.name}</td>
            <td>${product.category_name || 'N/A'}</td>
            <td>R$ ${product.price.toFixed(2)}</td>
            <td>
                <span class="badge ${getStockBadgeClass(product.stock)}">
                    ${product.stock}
                </span>
            </td>
            <td>
                <span class="badge ${product.active ? 'bg-success' : 'bg-secondary'}">
                    ${product.active ? 'Ativo' : 'Inativo'}
                </span>
            </td>
            <td class="table-actions">
                <button class="btn btn-sm btn-outline-primary" onclick="editProduct(${product.id})">
                    <i class="fas fa-edit"></i>
                </button>
                <button class="btn btn-sm btn-outline-warning" onclick="showStockModal(${product.id}, '${product.name}', ${product.stock})">
                    <i class="fas fa-boxes"></i>
                </button>
                <button class="btn btn-sm btn-outline-danger" onclick="deleteProduct(${product.id})">
                    <i class="fas fa-trash"></i>
                </button>
            </td>
        </tr>
    `).join('');
}

function getStockBadgeClass(stock) {
    if (stock <= 10) return 'badge-low-stock';
    if (stock <= 50) return 'badge-medium-stock';
    return 'badge-high-stock';
}

async function editProduct(id) {
    try {
        const response = await apiCall(`/products/${id}`);
        const product = response.data;
        
        // Fill form
        document.getElementById('product-id').value = product.id;
        document.getElementById('product-name').value = product.name;
        document.getElementById('product-description').value = product.description || '';
        document.getElementById('product-price').value = product.price;
        document.getElementById('product-stock').value = product.stock;
        document.getElementById('product-category').value = product.category_id;
        document.getElementById('product-active').checked = product.active;
        
        // Update modal title
        document.getElementById('productModalTitle').textContent = 'Editar Produto';
        
        // Show modal
        new bootstrap.Modal(document.getElementById('productModal')).show();
        
    } catch (error) {
        showAlert('error', 'Erro ao carregar produto');
    }
}

async function saveProduct() {
    try {
        const id = document.getElementById('product-id').value;
        const isEdit = !!id;
        
        const productData = {
            name: document.getElementById('product-name').value,
            description: document.getElementById('product-description').value,
            price: parseFloat(document.getElementById('product-price').value),
            stock: parseInt(document.getElementById('product-stock').value),
            category_id: parseInt(document.getElementById('product-category').value),
            active: document.getElementById('product-active').checked
        };
        
        const endpoint = isEdit ? `/products/${id}` : '/products';
        const method = isEdit ? 'PUT' : 'POST';
        
        await apiCall(endpoint, {
            method: method,
            body: JSON.stringify(productData)
        });
        
        showAlert('success', `Produto ${isEdit ? 'atualizado' : 'criado'} com sucesso!`);
        
        // Close modal and refresh
        bootstrap.Modal.getInstance(document.getElementById('productModal')).hide();
        clearProductForm();
        loadProducts(currentPage);
        
    } catch (error) {
        showAlert('error', 'Erro ao salvar produto');
    }
}

async function deleteProduct(id) {
    if (!confirm('Tem certeza que deseja excluir este produto?')) {
        return;
    }
    
    try {
        await apiCall(`/products/${id}`, { method: 'DELETE' });
        showAlert('success', 'Produto excluído com sucesso!');
        loadProducts(currentPage);
    } catch (error) {
        showAlert('error', 'Erro ao excluir produto');
    }
}

function clearProductForm() {
    document.getElementById('productForm').reset();
    document.getElementById('product-id').value = '';
    document.getElementById('productModalTitle').textContent = 'Novo Produto';
}

// Stock management
function showStockModal(id, name, currentStock) {
    document.getElementById('stock-product-id').value = id;
    document.getElementById('stock-product-name').textContent = name;
    document.getElementById('stock-current').textContent = currentStock;
    document.getElementById('stock-quantity').value = '';
    document.getElementById('stock-reason').value = '';
    
    new bootstrap.Modal(document.getElementById('stockModal')).show();
}

async function updateStock() {
    try {
        const id = document.getElementById('stock-product-id').value;
        const quantity = parseInt(document.getElementById('stock-quantity').value);
        const reason = document.getElementById('stock-reason').value;
        
        await apiCall(`/products/${id}/stock`, {
            method: 'PATCH',
            body: JSON.stringify({
                quantity: quantity,
                reason: reason
            })
        });
        
        showAlert('success', 'Estoque atualizado com sucesso!');
        bootstrap.Modal.getInstance(document.getElementById('stockModal')).hide();
        loadProducts(currentPage);
        
    } catch (error) {
        showAlert('error', 'Erro ao atualizar estoque');
    }
}

// Category functions
async function loadCategories() {
    try {
        const response = await apiCall('/categories/active');
        categories = response.data;
        
        // Update category selects
        updateCategorySelects();
        
    } catch (error) {
        console.error('Failed to load categories:', error);
    }
}

function updateCategorySelects() {
    const selects = ['category-filter', 'product-category'];
    
    selects.forEach(selectId => {
        const select = document.getElementById(selectId);
        if (select) {
            // Keep first option for filter
            if (selectId === 'category-filter') {
                select.innerHTML = '<option value="">Todas as Categorias</option>';
            } else {
                select.innerHTML = '<option value="">Selecione uma categoria</option>';
            }
            
            categories.forEach(category => {
                select.innerHTML += `<option value="${category.id}">${category.name}</option>`;
            });
        }
    });
}

async function loadCategoriesTable() {
    try {
        const response = await apiCall('/categories?with_count=true');
        renderCategoriesTable(response.data);
    } catch (error) {
        document.getElementById('categories-table-body').innerHTML = 
            '<tr><td colspan="6" class="text-center text-danger">Erro ao carregar categorias</td></tr>';
    }
}

function renderCategoriesTable(categories) {
    const tbody = document.getElementById('categories-table-body');
    
    if (!categories || categories.length === 0) {
        tbody.innerHTML = '<tr><td colspan="6" class="text-center">Nenhuma categoria encontrada</td></tr>';
        return;
    }
    
    tbody.innerHTML = categories.map(category => `
        <tr>
            <td>${category.id}</td>
            <td>${category.name}</td>
            <td>${category.description || 'N/A'}</td>
            <td>${category.product_count || 0}</td>
            <td>
                <span class="badge ${category.active ? 'bg-success' : 'bg-secondary'}">
                    ${category.active ? 'Ativa' : 'Inativa'}
                </span>
            </td>
            <td class="table-actions">
                <button class="btn btn-sm btn-outline-primary" onclick="editCategory(${category.id})">
                    <i class="fas fa-edit"></i>
                </button>
                <button class="btn btn-sm btn-outline-danger" onclick="deleteCategory(${category.id})" ${category.product_count > 0 ? 'disabled' : ''}>
                    <i class="fas fa-trash"></i>
                </button>
            </td>
        </tr>
    `).join('');
}

async function editCategory(id) {
    try {
        const response = await apiCall(`/categories/${id}`);
        const category = response.data;
        
        // Fill form
        document.getElementById('category-id').value = category.id;
        document.getElementById('category-name').value = category.name;
        document.getElementById('category-description').value = category.description || '';
        document.getElementById('category-active').checked = category.active;
        
        // Update modal title
        document.getElementById('categoryModalTitle').textContent = 'Editar Categoria';
        
        // Show modal
        new bootstrap.Modal(document.getElementById('categoryModal')).show();
        
    } catch (error) {
        showAlert('error', 'Erro ao carregar categoria');
    }
}

async function saveCategory() {
    try {
        const id = document.getElementById('category-id').value;
        const isEdit = !!id;
        
        const categoryData = {
            name: document.getElementById('category-name').value,
            description: document.getElementById('category-description').value,
            active: document.getElementById('category-active').checked
        };
        
        const endpoint = isEdit ? `/categories/${id}` : '/categories';
        const method = isEdit ? 'PUT' : 'POST';
        
        await apiCall(endpoint, {
            method: method,
            body: JSON.stringify(categoryData)
        });
        
        showAlert('success', `Categoria ${isEdit ? 'atualizada' : 'criada'} com sucesso!`);
        
        // Close modal and refresh
        bootstrap.Modal.getInstance(document.getElementById('categoryModal')).hide();
        clearCategoryForm();
        loadCategoriesTable();
        loadCategories(); // Refresh dropdown
        
    } catch (error) {
        showAlert('error', 'Erro ao salvar categoria');
    }
}

async function deleteCategory(id) {
    if (!confirm('Tem certeza que deseja excluir esta categoria?')) {
        return;
    }
    
    try {
        await apiCall(`/categories/${id}`, { method: 'DELETE' });
        showAlert('success', 'Categoria excluída com sucesso!');
        loadCategoriesTable();
        loadCategories(); // Refresh dropdown
    } catch (error) {
        showAlert('error', 'Erro ao excluir categoria');
    }
}

function clearCategoryForm() {
    document.getElementById('categoryForm').reset();
    document.getElementById('category-id').value = '';
    document.getElementById('categoryModalTitle').textContent = 'Nova Categoria';
}

// Low stock products
async function loadLowStockProducts() {
    try {
        const threshold = document.getElementById('stock-threshold').value || 10;
        const response = await apiCall(`/products/low-stock?threshold=${threshold}`);
        
        renderLowStockTable(response.data.products);
        
    } catch (error) {
        document.getElementById('low-stock-table-body').innerHTML = 
            '<tr><td colspan="6" class="text-center text-danger">Erro ao carregar produtos com estoque baixo</td></tr>';
    }
}

function renderLowStockTable(products) {
    const tbody = document.getElementById('low-stock-table-body');
    
    if (!products || products.length === 0) {
        tbody.innerHTML = '<tr><td colspan="6" class="text-center">Nenhum produto com estoque baixo</td></tr>';
        return;
    }
    
    tbody.innerHTML = products.map(product => `
        <tr>
            <td>${product.id}</td>
            <td>${product.name}</td>
            <td>${product.category_name || 'N/A'}</td>
            <td>R$ ${product.price.toFixed(2)}</td>
            <td>
                <span class="badge badge-low-stock">
                    ${product.stock}
                </span>
            </td>
            <td class="table-actions">
                <button class="btn btn-sm btn-outline-warning" onclick="showStockModal(${product.id}, '${product.name}', ${product.stock})">
                    <i class="fas fa-boxes"></i> Repor
                </button>
            </td>
        </tr>
    `).join('');
}

// Pagination
function renderPagination(containerId, data) {
    const container = document.getElementById(containerId);
    
    if (!data || data.total_pages <= 1) {
        container.innerHTML = '';
        return;
    }
    
    let html = '<ul class="pagination justify-content-center">';
    
    // Previous button
    if (data.page > 1) {
        html += `<li class="page-item"><a class="page-link" href="#" onclick="loadProducts(${data.page - 1})">Anterior</a></li>`;
    }
    
    // Page numbers
    for (let i = Math.max(1, data.page - 2); i <= Math.min(data.total_pages, data.page + 2); i++) {
        html += `<li class="page-item ${i === data.page ? 'active' : ''}">
                    <a class="page-link" href="#" onclick="loadProducts(${i})">${i}</a>
                 </li>`;
    }
    
    // Next button
    if (data.page < data.total_pages) {
        html += `<li class="page-item"><a class="page-link" href="#" onclick="loadProducts(${data.page + 1})">Próximo</a></li>`;
    }
    
    html += '</ul>';
    container.innerHTML = html;
}

// Utility functions
function showAlert(type, message) {
    // Create alert element
    const alertDiv = document.createElement('div');
    alertDiv.className = `alert alert-${type === 'error' ? 'danger' : type} alert-dismissible fade show position-fixed`;
    alertDiv.style.cssText = 'top: 20px; right: 20px; z-index: 9999; min-width: 300px;';
    
    alertDiv.innerHTML = `
        ${message}
        <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
    `;
    
    document.body.appendChild(alertDiv);
    
    // Auto remove after 5 seconds
    setTimeout(() => {
        if (alertDiv.parentNode) {
            alertDiv.remove();
        }
    }, 5000);
}

// Modal event listeners
document.getElementById('productModal').addEventListener('hidden.bs.modal', clearProductForm);
document.getElementById('categoryModal').addEventListener('hidden.bs.modal', clearCategoryForm);