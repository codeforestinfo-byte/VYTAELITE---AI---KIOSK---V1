<template>
	<div class="admin-app">
		<div v-if="!isAuthenticated" class="login-page">
			<div class="login-card">
				<div class="login-header">
					<span class="material-icons">spa</span>
					<h1>VYTA Admin</h1>
					<p>Sign in to manage products</p>
				</div>
				<form @submit.prevent="handleLogin">
					<div class="form-group">
						<label>Email</label>
						<input v-model="loginForm.email" type="email" required placeholder="admin@example.com" />
					</div>
					<div class="form-group">
						<label>Password</label>
						<input v-model="loginForm.password" type="password" required placeholder="Enter password" />
					</div>
					<div v-if="loginError" class="login-error">{{ loginError }}</div>
					<button type="submit" class="btn-primary full-width" :disabled="loginLoading">
						{{ loginLoading ? 'Signing in...' : 'Sign In' }}
					</button>
				</form>
				<p class="login-hint">Use your Directus admin credentials</p>
			</div>
		</div>

		<template v-else>
			<div class="sidebar">
				<div class="sidebar-header">
					<div class="logo">
						<span class="material-icons">spa</span>
						<span class="logo-text">VYTA</span>
					</div>
					<span class="logo-sub">Admin Panel</span>
				</div>
				<nav class="sidebar-nav">
					<a href="#" :class="['nav-item', { active: currentView === 'products' }]" @click.prevent="currentView = 'products'">
						<span class="material-icons">inventory_2</span>
						Products
					</a>
					<a href="#" :class="['nav-item', { active: currentView === 'inventory' }]" @click.prevent="currentView = 'inventory'; fetchInventory()">
						<span class="material-icons">warehouse</span>
						Inventory
					</a>
				</nav>
				<div class="sidebar-footer">
					<a href="#" class="nav-item" @click.prevent="handleLogout">
						<span class="material-icons">logout</span>
						Sign Out
					</a>
				</div>
			</div>

			<div class="main-content">
				<header class="top-bar">
					<div class="top-bar-left">
						<h1 class="page-title">{{ viewTitles[currentView] }}</h1>
					</div>
					<div class="top-bar-right">
						<div class="api-status" :class="{ connected: apiConnected }">
							<span class="status-dot"></span>
							{{ apiConnected ? 'Connected' : 'Disconnected' }}
						</div>
						<button class="btn-icon" @click="fetchProducts" title="Refresh">
							<span class="material-icons">refresh</span>
						</button>
					</div>
				</header>

				<div class="content-area">
					<!-- PRODUCTS VIEW -->
					<div v-if="currentView === 'products'" class="products-view">
						<div class="products-toolbar">
							<div class="search-box">
								<span class="material-icons">search</span>
								<input v-model="searchQuery" type="text" placeholder="Search products..." />
								<button v-if="searchQuery" @click="searchQuery = ''">
									<span class="material-icons">close</span>
								</button>
							</div>
							<div class="toolbar-actions">
								<select v-model="selectedCategory" class="category-filter">
									<option value="all">All Categories</option>
									<option v-for="cat in categories" :key="cat.value" :value="cat.value">{{ cat.label }}</option>
								</select>
								<button class="btn-primary" @click="openCreateModal">
									<span class="material-icons">add</span>
									Add Product
								</button>
							</div>
						</div>

						<div v-if="loading" class="loading-state">
							<div class="spinner"></div>
							<p>Loading products...</p>
						</div>

						<div v-else-if="filteredProducts.length === 0" class="empty-state">
							<span class="material-icons">inventory_2</span>
							<h3>No products found</h3>
							<p>Try adjusting your search or add a new product</p>
							<button class="btn-primary" @click="openCreateModal">Add Product</button>
						</div>

						<div v-else class="products-grid">
							<div v-for="product in paginatedProducts" :key="product.id" class="product-card">
								<div class="card-image">
									<img v-if="product.image_url" :src="product.image_url" :alt="product.name" @error="e => e.target.style.display='none'" />
									<div v-else class="image-placeholder">
										<span class="material-icons">image</span>
									</div>
									<div class="card-badge" :style="{ background: getCategoryColor(product.category) }">
										{{ product.category.replace('_', ' ') }}
									</div>
									<div class="card-actions">
										<button @click="openEditModal(product)" title="Edit">
											<span class="material-icons">edit</span>
										</button>
										<button @click="openStockAdjustModal(product)" title="Adjust Stock">
											<span class="material-icons">inventory</span>
										</button>
										<button class="delete-btn" @click="deleteProduct(product.id)" title="Delete">
											<span class="material-icons">delete</span>
										</button>
									</div>
								</div>
								<div class="card-content">
									<h3>{{ product.name }}</h3>
									<p class="brand">{{ product.brand }}</p>
									<div class="card-meta">
										<div class="meta-item">
											<span class="label">Price</span>
											<span class="value">{{ formatPrice(product.price) }}</span>
										</div>
										<div class="meta-item">
											<span class="label">Stock</span>
											<span :class="['value', `stock-${getStockStatus(product.stock_quantity, product.reorder_level)}`]">
												{{ product.stock_quantity ?? 0 }}
											</span>
										</div>
										<div v-if="product.sku" class="meta-item">
											<span class="label">SKU</span>
											<span class="value sku-value">{{ product.sku }}</span>
										</div>
									</div>
									<div class="card-badges">
										<span :class="['stock-badge', `stock-${getStockStatus(product.stock_quantity, product.reorder_level)}`]">
											{{ getStockText(product.stock_quantity, product.reorder_level) }}
										</span>
										<span v-if="product.supplier" class="supplier-badge">{{ product.supplier }}</span>
									</div>
								</div>
							</div>
						</div>

						<div v-if="totalPages > 1" class="pagination">
							<button :disabled="currentPage === 1" @click="currentPage--">
								<span class="material-icons">chevron_left</span>
							</button>
							<button v-for="p in displayedPages" :key="p"
								:class="{ active: p === currentPage }"
								@click="typeof p === 'number' && (currentPage = p)"
								:disabled="p === '...'">
								{{ p }}
							</button>
							<button :disabled="currentPage === totalPages" @click="currentPage++">
								<span class="material-icons">chevron_right</span>
							</button>
						</div>
					</div>

					<!-- INVENTORY VIEW -->
					<div v-if="currentView === 'inventory'" class="inventory-view">
						<div class="inventory-header">
							<h2>Inventory Management</h2>
							<div class="inventory-stats">
								<div class="inv-stat-card">
									<span class="material-icons inv-stat-icon warning">warning</span>
									<div class="inv-stat-info">
										<span class="inv-stat-value">{{ lowStockProducts.length }}</span>
										<span class="inv-stat-label">Low Stock</span>
									</div>
								</div>
								<div class="inv-stat-card">
									<span class="material-icons inv-stat-icon success">check_circle</span>
									<div class="inv-stat-info">
										<span class="inv-stat-value">{{ inventoryTransactions.length }}</span>
										<span class="inv-stat-label">Transactions</span>
									</div>
								</div>
							</div>
						</div>

						<div class="inventory-section">
							<h3>Low Stock Products</h3>
							<div v-if="loadingInventory" class="inv-loading">
								<div class="spinner"></div>
							</div>
							<div v-else-if="lowStockProducts.length === 0" class="inv-empty">
								<span class="material-icons">check_circle</span>
								<p>All products are well-stocked</p>
							</div>
							<table v-else class="inv-table">
								<thead>
									<tr>
										<th>Product</th>
										<th>SKU</th>
										<th>Stock</th>
										<th>Reorder</th>
										<th>Status</th>
										<th>Action</th>
									</tr>
								</thead>
								<tbody>
									<tr v-for="p in lowStockProducts" :key="p.id">
										<td><strong>{{ p.name }}</strong></td>
										<td>{{ p.sku || '-' }}</td>
										<td>{{ p.stock_quantity }}</td>
										<td>{{ p.reorder_level }}</td>
										<td>
											<span :class="['stock-badge', `stock-${getStockStatus(p.stock_quantity, p.reorder_level)}`]">
												{{ getStockText(p.stock_quantity, p.reorder_level) }}
											</span>
										</td>
										<td>
											<button class="btn-sm" @click="openStockAdjustModal(p)">
												<span class="material-icons">edit</span>
											</button>
										</td>
									</tr>
								</tbody>
							</table>
						</div>

						<div class="inventory-section">
							<h3>Recent Transactions</h3>
							<table v-if="inventoryTransactions.length > 0" class="inv-table">
								<thead>
									<tr>
										<th>Date</th>
										<th>Product</th>
										<th>Type</th>
										<th>Qty</th>
										<th>Reason</th>
									</tr>
								</thead>
								<tbody>
									<tr v-for="t in inventoryTransactions" :key="t.id">
										<td>{{ formatDate(t.created_at) }}</td>
										<td>{{ getProductName(t.product_id) }}</td>
										<td><span :class="['type-badge', `type-${t.transaction_type}`]">{{ t.transaction_type }}</span></td>
										<td :class="t.quantity_change > 0 ? 'qty-positive' : 'qty-negative'">
											{{ t.quantity_change > 0 ? '+' : '' }}{{ t.quantity_change }}
										</td>
										<td>{{ t.reason || '-' }}</td>
									</tr>
								</tbody>
							</table>
							<div v-else class="inv-empty">
								<span class="material-icons">receipt_long</span>
								<p>No transactions yet</p>
							</div>
						</div>
					</div>
				</div>
			</div>
		</template>

		<!-- PRODUCT MODAL -->
		<div v-if="showModal" class="modal-overlay" @click.self="closeModal">
			<div class="modal modal-lg">
				<div class="modal-header">
					<h2>{{ editingProduct ? 'Edit Product' : 'Create New Product' }}</h2>
					<button class="modal-close" @click="closeModal">
						<span class="material-icons">close</span>
					</button>
				</div>
				<div class="modal-body">
					<form @submit.prevent="handleSubmit">
						<!-- TAB NAVIGATION -->
						<div class="form-tabs">
							<button type="button" :class="['form-tab', { active: activeTab === 'basic' }]" @click="activeTab = 'basic'">
								<span class="material-icons">info</span> Basic Info
							</button>
							<button type="button" :class="['form-tab', { active: activeTab === 'inventory' }]" @click="activeTab = 'inventory'">
								<span class="material-icons">warehouse</span> Inventory
							</button>
							<button type="button" :class="['form-tab', { active: activeTab === 'attributes' }]" @click="activeTab = 'attributes'">
								<span class="material-icons">tune</span> Attributes
							</button>
						</div>

						<!-- BASIC INFO TAB -->
						<div v-show="activeTab === 'basic'" class="tab-content">
							<div class="form-section">
								<h4 class="section-title">Product Details</h4>
								<div class="form-grid">
									<div class="form-group full">
										<label>Product Name *</label>
										<input v-model="formData.name" type="text" required placeholder="Enter product name" />
									</div>
									<div class="form-group">
										<label>Category *</label>
										<select v-model="formData.category" required>
											<option value="">Select category</option>
											<option v-for="cat in categories" :key="cat.value" :value="cat.value">{{ cat.label }}</option>
										</select>
									</div>
									<div class="form-group">
										<label>Brand</label>
										<input v-model="formData.brand" type="text" placeholder="Enter brand name" />
									</div>
									<div class="form-group">
										<label>Price *</label>
										<div class="input-prefix">
											<span>$</span>
											<input v-model="formData.price" type="number" step="0.01" min="0" required placeholder="0.00" />
										</div>
									</div>
									<div class="form-group">
										<label>Status</label>
										<select v-model="formData.is_active">
											<option :value="true">Active</option>
											<option :value="false">Inactive</option>
										</select>
									</div>
									<div class="form-group full">
										<label>Description</label>
										<textarea v-model="formData.description" rows="3" placeholder="Enter product description"></textarea>
									</div>
									<div class="form-group full">
										<label>Image URL</label>
										<input v-model="formData.image_url" type="url" placeholder="https://example.com/image.jpg" />
										<div v-if="formData.image_url" class="image-preview">
											<img :src="formData.image_url" alt="Preview" @error="e => e.target.style.display = 'none'" />
										</div>
									</div>
								</div>
							</div>
						</div>

						<!-- INVENTORY TAB -->
						<div v-show="activeTab === 'inventory'" class="tab-content">
							<div class="form-section">
								<h4 class="section-title">Stock Management</h4>
								<div class="form-grid">
									<div class="form-group">
										<label>SKU</label>
										<input v-model="formData.sku" type="text" placeholder="e.g., PROTEIN-001" />
										<span class="field-hint">Unique product identifier</span>
									</div>
									<div class="form-group">
										<label>Stock Quantity</label>
										<input v-model="formData.stock_quantity" type="number" min="0" placeholder="0" />
									</div>
									<div class="form-group">
										<label>Reorder Level</label>
										<input v-model="formData.reorder_level" type="number" min="0" placeholder="5" />
										<span class="field-hint">Alert when stock falls below this</span>
									</div>
									<div class="form-group">
										<label>Cost Price</label>
										<div class="input-prefix">
											<span>$</span>
											<input v-model="formData.cost_price" type="number" step="0.01" min="0" placeholder="0.00" />
										</div>
									</div>
									<div class="form-group full">
										<label>Supplier</label>
										<input v-model="formData.supplier" type="text" placeholder="Supplier name" />
									</div>
								</div>
							</div>
						</div>

						<!-- ATTRIBUTES TAB -->
						<div v-show="activeTab === 'attributes'" class="tab-content">
							<div class="form-section">
								<h4 class="section-title">Product Attributes</h4>
								<div class="form-grid">
									<div class="form-group">
										<label>Servings</label>
										<input v-model="formData.servings" type="number" min="1" placeholder="Number of servings" />
									</div>
									<div class="form-group">
										<label>Protein (g)</label>
										<input v-model="formData.protein_g" type="number" step="0.1" min="0" placeholder="0" />
									</div>
									<div class="form-group">
										<label>Caffeine (mg)</label>
										<input v-model="formData.caffeine_mg" type="number" min="0" placeholder="0" />
									</div>
								</div>
							</div>

							<div class="form-section">
								<h4 class="section-title">Dietary Labels</h4>
								<div class="checkbox-grid">
									<label v-for="l in dietaryOptions" :key="l" class="checkbox-item">
										<input type="checkbox" :value="l" v-model="formData.dietary_labels" />
										<span>{{ l.replace('_', ' ') }}</span>
									</label>
								</div>
							</div>

							<div class="form-section">
								<h4 class="section-title">Allergens</h4>
								<div class="checkbox-grid">
									<label v-for="a in allergenOptions" :key="a" class="checkbox-item">
										<input type="checkbox" :value="a" v-model="formData.allergens" />
										<span>{{ a }}</span>
									</label>
								</div>
							</div>

							<div class="form-section">
								<h4 class="section-title">Benefits</h4>
								<div class="checkbox-grid">
									<label v-for="b in benefitOptions" :key="b" class="checkbox-item">
										<input type="checkbox" :value="b" v-model="formData.benefits" />
										<span>{{ b.replace('_', ' ') }}</span>
									</label>
								</div>
							</div>
						</div>

						<div class="modal-footer">
							<button type="button" class="btn-outline" @click="closeModal">Cancel</button>
							<button type="submit" class="btn-primary" :disabled="saving">
								{{ saving ? 'Saving...' : (editingProduct ? 'Update Product' : 'Create Product') }}
							</button>
						</div>
					</form>
				</div>
			</div>
		</div>

		<!-- STOCK ADJUST MODAL -->
		<div v-if="showStockModal" class="modal-overlay" @click.self="closeStockModal">
			<div class="modal modal-sm">
				<div class="modal-header">
					<h2>Adjust Stock</h2>
					<button class="modal-close" @click="closeStockModal">
						<span class="material-icons">close</span>
					</button>
				</div>
				<div class="modal-body">
					<div class="stock-product-info">
						<strong>{{ stockAdjustProduct?.name }}</strong>
						<span class="current-stock">Current: {{ stockAdjustProduct?.stock_quantity }}</span>
					</div>
					<form @submit.prevent="handleStockAdjust">
						<div class="form-group">
							<label>Transaction Type *</label>
							<select v-model="stockAdjustForm.transaction_type" required>
								<option value="">Select type</option>
								<option value="restock">Restock (Add)</option>
								<option value="sale">Sale (Remove)</option>
								<option value="adjustment">Adjustment</option>
								<option value="return">Return (Add)</option>
							</select>
						</div>
						<div class="form-group">
							<label>Quantity *</label>
							<input v-model="stockAdjustForm.quantity_change" type="number" required placeholder="e.g., 10 or -10" />
							<span class="field-hint">Use negative for sales/removals</span>
						</div>
						<div class="form-group">
							<label>Reason</label>
							<textarea v-model="stockAdjustForm.reason" rows="2" placeholder="Optional reason"></textarea>
						</div>
						<div class="modal-footer">
							<button type="button" class="btn-outline" @click="closeStockModal">Cancel</button>
							<button type="submit" class="btn-primary" :disabled="adjustingStock">
								{{ adjustingStock ? 'Saving...' : 'Save' }}
							</button>
						</div>
					</form>
				</div>
			</div>
		</div>
	</div>
</template>

<script>
import { ref, computed, onMounted, watch } from 'vue';

const API_BASE = 'http://localhost:8055';
const BACKEND_API = 'http://localhost:8000';

export default {
	name: 'App',
	setup() {
		const token = ref(localStorage.getItem('directus_token') || '');
		const isAuthenticated = ref(!!token.value);
		const loginForm = ref({ email: '', password: '' });
		const loginError = ref('');
		const loginLoading = ref(false);

		const products = ref([]);
		const loading = ref(true);
		const apiConnected = ref(false);
		const currentView = ref('products');
		const searchQuery = ref('');
		const selectedCategory = ref('all');
		const showModal = ref(false);
		const editingProduct = ref(null);
		const currentPage = ref(1);
		const itemsPerPage = ref(12);
		const saving = ref(false);
		const activeTab = ref('basic');

		const showStockModal = ref(false);
		const stockAdjustProduct = ref(null);
		const adjustingStock = ref(false);
		const loadingInventory = ref(false);
		const lowStockProducts = ref([]);
		const inventoryTransactions = ref([]);
		const stockAdjustForm = ref({ quantity_change: '', transaction_type: '', reason: '' });

		const viewTitles = { products: 'Product Manager', inventory: 'Inventory Management' };

		const categories = ref([
			{ value: 'protein', label: 'Protein' }, { value: 'creatine', label: 'Creatine' },
			{ value: 'pre_workout', label: 'Pre-Workout' }, { value: 'vitamin', label: 'Vitamins' },
			{ value: 'mineral', label: 'Minerals' }, { value: 'amino_acids', label: 'Amino Acids' },
			{ value: 'adaptogen', label: 'Adaptogens' }, { value: 'nootropic', label: 'Nootropics' },
			{ value: 'electrolytes', label: 'Electrolytes' }, { value: 'sleep_support', label: 'Sleep' },
			{ value: 'probiotic', label: 'Probiotics' }, { value: 'collagen', label: 'Collagen' },
			{ value: 'greens', label: 'Greens' }, { value: 'fiber', label: 'Fiber' },
			{ value: 'omega3', label: 'Omega-3' }, { value: 'multivitamin', label: 'Multi' },
		]);

		const defaultForm = {
			name: '', description: '', category: '', brand: '', price: '',
			image_url: '', servings: '', protein_g: '', caffeine_mg: '',
			dietary_labels: [], allergens: [], benefits: [],
			sku: '', stock_quantity: 0, reorder_level: 5, cost_price: '',
			supplier: '', is_active: true,
		};
		const formData = ref({ ...defaultForm });

		const dietaryOptions = ['vegan','vegetarian','gluten_free','dairy_free','soy_free','sugar_free','keto','paleo','raw','organic','non_gmo'];
		const allergenOptions = ['milk','eggs','fish','shellfish','tree_nuts','peanuts','wheat','soybeans','sesame'];
		const benefitOptions = ['muscle_building','recovery','weight_management','energy','performance','endurance','strength','focus','sleep','relaxation','stress_relief','immunity','digestive_health','heart_health','brain_health','joint_health','skin_health','bone_health','overall_health','hydration'];

		const authHeaders = computed(() => ({
			'Authorization': `Bearer ${token.value}`,
			'Content-Type': 'application/json',
		}));

		const filteredProducts = computed(() => {
			let result = [...products.value];
			if (selectedCategory.value !== 'all') result = result.filter(p => p.category === selectedCategory.value);
			if (searchQuery.value) {
				const q = searchQuery.value.toLowerCase();
				result = result.filter(p => p.name.toLowerCase().includes(q) || p.brand?.toLowerCase().includes(q));
			}
			return result;
		});

		const paginatedProducts = computed(() => {
			const start = (currentPage.value - 1) * itemsPerPage.value;
			return filteredProducts.value.slice(start, start + itemsPerPage.value);
		});

		const totalPages = computed(() => Math.ceil(filteredProducts.value.length / itemsPerPage.value));

		const displayedPages = computed(() => {
			const pages = [];
			const total = totalPages.value;
			const current = currentPage.value;
			if (total <= 7) { for (let i = 1; i <= total; i++) pages.push(i); }
			else {
				pages.push(1);
				if (current > 3) pages.push('...');
				for (let i = Math.max(2, current - 1); i <= Math.min(total - 1, current + 1); i++) pages.push(i);
				if (current < total - 2) pages.push('...');
				pages.push(total);
			}
			return pages;
		});

		const getStockStatus = (stock, reorder) => {
			if (stock <= 0) return 'out';
			if (stock <= (reorder || 5)) return 'low';
			return 'ok';
		};

		const getStockText = (stock, reorder) => {
			if (stock <= 0) return 'Out of Stock';
			if (stock <= (reorder || 5)) return 'Low Stock';
			return 'In Stock';
		};

		const formatPrice = (p) => new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(p || 0);
		const formatDate = (d) => d ? new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }) : '-';
		const getProductName = (id) => products.value.find(p => p.id === id)?.name || 'Unknown';
		const getCategoryColor = (c) => ({ protein:'#10b981', creatine:'#3b82f6', pre_workout:'#f59e0b', vitamin:'#8b5cf6', mineral:'#06b6d4', amino_acids:'#ec4899', adaptogen:'#84cc16', nootropic:'#6366f1', electrolytes:'#0ea5e9', sleep_support:'#64748b', probiotic:'#f97316', collagen:'#d946ef', greens:'#22c55e', fiber:'#a3a3a3', omega3:'#2dd4bf', multivitamin:'#a855f7' })[c] || '#6b7280';

		const handleLogin = async () => {
			loginLoading.value = true;
			loginError.value = '';
			try {
				const res = await fetch(`${API_BASE}/auth/login`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(loginForm.value) });
				const data = await res.json();
				if (!res.ok) throw new Error(data.errors?.[0]?.message || 'Login failed');
				token.value = data.data.access_token;
				localStorage.setItem('directus_token', token.value);
				isAuthenticated.value = true;
				await fetchProducts();
			} catch (e) { loginError.value = e.message; }
			finally { loginLoading.value = false; }
		};

		const handleLogout = () => {
			token.value = '';
			localStorage.removeItem('directus_token');
			isAuthenticated.value = false;
			products.value = [];
		};

		const fetchProducts = async () => {
			try {
				loading.value = true;
				const res = await fetch(`${API_BASE}/items/products?fields[]=*&sort=created_at&limit=-1`, { headers: authHeaders.value });
				if (!res.ok) throw new Error('Failed');
				products.value = (await res.json()).data;
				apiConnected.value = true;
			} catch (e) {
				apiConnected.value = false;
				if (e.message.includes('401')) handleLogout();
			} finally { loading.value = false; }
		};

		const deleteProduct = async (id) => {
			if (!confirm('Delete this product?')) return;
			try {
				await fetch(`${API_BASE}/items/products/${id}`, { method: 'DELETE', headers: authHeaders.value });
				products.value = products.value.filter(p => p.id !== id);
			} catch (e) { alert('Failed to delete'); }
		};

		const openCreateModal = () => { editingProduct.value = null; formData.value = { ...defaultForm }; activeTab.value = 'basic'; showModal.value = true; };

		const openEditModal = (product) => {
			editingProduct.value = product;
			formData.value = {
				name: product.name || '', description: product.description || '',
				category: product.category || '', brand: product.brand || '',
				price: product.price || '', image_url: product.image_url || '',
				servings: product.attributes?.servings || '', protein_g: product.attributes?.protein_g || '',
				caffeine_mg: product.attributes?.caffeine_mg || '',
				dietary_labels: product.attributes?.dietary_labels || [],
				allergens: product.attributes?.allergens || [],
				benefits: product.attributes?.benefits || [],
				sku: product.sku || '', stock_quantity: product.stock_quantity || 0,
				reorder_level: product.reorder_level || 5, cost_price: product.cost_price || '',
				supplier: product.supplier || '', is_active: product.is_active !== false,
			};
			activeTab.value = 'basic';
			showModal.value = true;
		};

		const closeModal = () => { showModal.value = false; editingProduct.value = null; };

		const handleSubmit = async () => {
			saving.value = true;
			const data = {
				name: formData.value.name, description: formData.value.description,
				category: formData.value.category, brand: formData.value.brand,
				price: parseFloat(formData.value.price), image_url: formData.value.image_url,
				attributes: {
					dietary_labels: formData.value.dietary_labels, allergens: formData.value.allergens,
					benefits: formData.value.benefits, protein_g: parseFloat(formData.value.protein_g) || 0,
					caffeine_mg: parseInt(formData.value.caffeine_mg) || 0, servings: parseInt(formData.value.servings) || 0,
					contains_whey: formData.value.allergens.includes('milk'),
					contains_lactose: formData.value.allergens.includes('milk'), contains_gluten: false,
				},
				sku: formData.value.sku || null, stock_quantity: parseInt(formData.value.stock_quantity) || 0,
				reorder_level: parseInt(formData.value.reorder_level) || 5,
				cost_price: formData.value.cost_price ? parseFloat(formData.value.cost_price) : null,
				supplier: formData.value.supplier || null, is_active: formData.value.is_active,
			};
			try {
				const url = editingProduct.value ? `${API_BASE}/items/products/${editingProduct.value.id}` : `${API_BASE}/items/products`;
				await fetch(url, { method: editingProduct.value ? 'PATCH' : 'POST', headers: authHeaders.value, body: JSON.stringify(data) });
				closeModal();
				await fetchProducts();
			} catch (e) { alert('Failed to save product'); }
			finally { saving.value = false; }
		};

		const openStockAdjustModal = (product) => {
			stockAdjustProduct.value = product;
			stockAdjustForm.value = { quantity_change: '', transaction_type: '', reason: '' };
			showStockModal.value = true;
		};

		const closeStockModal = () => { showStockModal.value = false; stockAdjustProduct.value = null; };

		const handleStockAdjust = async () => {
			if (!stockAdjustProduct.value || !stockAdjustForm.value.transaction_type) return;
			adjustingStock.value = true;
			try {
				const res = await fetch(`${BACKEND_API}/api/v1/inventory/${stockAdjustProduct.value.id}`, {
					method: 'PATCH',
					headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token.value}` },
					body: JSON.stringify({
						product_id: stockAdjustProduct.value.id,
						quantity_change: parseInt(stockAdjustForm.value.quantity_change) || 0,
						transaction_type: stockAdjustForm.value.transaction_type,
						reason: stockAdjustForm.value.reason || 'Manual adjustment',
					}),
				});
				if (!res.ok) { const e = await res.json(); throw new Error(e.detail || 'Failed'); }
				closeStockModal();
				await fetchProducts();
			} catch (e) { alert('Failed: ' + e.message); }
			finally { adjustingStock.value = false; }
		};

		const fetchInventory = async () => {
			loadingInventory.value = true;
			try {
				const [low, txn] = await Promise.all([
					fetch(`${BACKEND_API}/api/v1/inventory/low-stock`, { headers: { 'Authorization': `Bearer ${token.value}` } }),
					fetch(`${BACKEND_API}/api/v1/inventory/transactions?limit=20`, { headers: { 'Authorization': `Bearer ${token.value}` } }),
				]);
				if (low.ok) lowStockProducts.value = await low.json();
				if (txn.ok) inventoryTransactions.value = await txn.json();
			} catch (e) { console.error(e); }
			finally { loadingInventory.value = false; }
		};

		watch([selectedCategory, searchQuery], () => { currentPage.value = 1; });
		onMounted(() => { if (isAuthenticated.value) fetchProducts(); });

		return {
			token, isAuthenticated, loginForm, loginError, loginLoading,
			products, loading, apiConnected, currentView, searchQuery, selectedCategory,
			showModal, editingProduct, currentPage, saving, activeTab,
			categories, formData, dietaryOptions, allergenOptions, benefitOptions,
			filteredProducts, paginatedProducts, totalPages, displayedPages, viewTitles,
			handleLogin, handleLogout, fetchProducts, deleteProduct,
			openCreateModal, openEditModal, closeModal, handleSubmit,
			formatPrice, getCategoryColor, getStockStatus, getStockText,
			showStockModal, stockAdjustProduct, adjustingStock, loadingInventory,
			lowStockProducts, inventoryTransactions, stockAdjustForm,
			openStockAdjustModal, closeStockModal, handleStockAdjust, fetchInventory,
			formatDate, getProductName,
		};
	},
};
</script>

<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body { font-family: 'Inter', -apple-system, BlinkMacSystemFont, sans-serif; background: #f1f5f9; color: #1a1a2e; }
.admin-app { min-height: 100vh; display: flex; }

.login-page { min-height: 100vh; display: flex; align-items: center; justify-content: center; background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%); }
.login-card { background: white; border-radius: 20px; padding: 40px; width: 100%; max-width: 400px; box-shadow: 0 25px 50px rgba(0,0,0,0.25); }
.login-header { text-align: center; margin-bottom: 32px; }
.login-header .material-icons { font-size: 48px; color: #667eea; }
.login-header h1 { font-size: 24px; margin: 12px 0 4px; }
.login-header p { color: #64748b; font-size: 14px; }
.login-error { background: #fee2e2; color: #dc2626; padding: 12px; border-radius: 8px; margin-bottom: 16px; font-size: 14px; text-align: center; }
.login-hint { text-align: center; color: #94a3b8; font-size: 12px; margin-top: 16px; }
.full-width { width: 100%; justify-content: center; }

.sidebar { width: 240px; background: linear-gradient(180deg, #1a1a2e 0%, #16213e 100%); color: white; display: flex; flex-direction: column; position: fixed; height: 100vh; z-index: 100; }
.sidebar-header { padding: 24px; border-bottom: 1px solid rgba(255,255,255,0.1); }
.logo { display: flex; align-items: center; gap: 12px; font-size: 24px; font-weight: 700; }
.logo .material-icons { font-size: 32px; color: #667eea; }
.logo-sub { font-size: 12px; color: rgba(255,255,255,0.5); margin-top: 4px; display: block; }
.sidebar-nav { flex: 1; padding: 16px 12px; display: flex; flex-direction: column; gap: 4px; }
.nav-item { display: flex; align-items: center; gap: 12px; padding: 12px 16px; border-radius: 10px; color: rgba(255,255,255,0.7); text-decoration: none; font-size: 14px; font-weight: 500; transition: all 0.2s; cursor: pointer; }
.nav-item:hover { background: rgba(255,255,255,0.1); color: white; }
.nav-item.active { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; }
.sidebar-footer { padding: 16px 12px; border-top: 1px solid rgba(255,255,255,0.1); }

.main-content { flex: 1; margin-left: 240px; display: flex; flex-direction: column; }
.top-bar { background: white; padding: 16px 32px; display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid #e2e8f0; position: sticky; top: 0; z-index: 99; }
.page-title { font-size: 20px; font-weight: 700; }
.top-bar-right { display: flex; align-items: center; gap: 16px; }
.api-status { display: flex; align-items: center; gap: 8px; font-size: 13px; color: #64748b; }
.status-dot { width: 8px; height: 8px; border-radius: 50%; background: #ef4444; }
.api-status.connected .status-dot { background: #10b981; }
.content-area { padding: 32px; flex: 1; }

.btn-primary { display: inline-flex; align-items: center; gap: 8px; padding: 10px 20px; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; border: none; border-radius: 10px; font-size: 14px; font-weight: 600; cursor: pointer; transition: all 0.2s; }
.btn-primary:hover { transform: translateY(-2px); box-shadow: 0 4px 15px rgba(102,126,234,0.4); }
.btn-primary:disabled { opacity: 0.6; cursor: not-allowed; transform: none; }
.btn-outline { display: inline-flex; align-items: center; gap: 8px; padding: 10px 20px; background: white; color: #64748b; border: 1px solid #e2e8f0; border-radius: 10px; font-size: 14px; font-weight: 600; cursor: pointer; }
.btn-icon { background: #f1f5f9; border: none; width: 40px; height: 40px; border-radius: 10px; cursor: pointer; display: flex; align-items: center; justify-content: center; }
.btn-icon:hover { background: #e2e8f0; }
.btn-sm { background: #f1f5f9; border: none; width: 32px; height: 32px; border-radius: 8px; cursor: pointer; display: flex; align-items: center; justify-content: center; }
.btn-sm:hover { background: #e2e8f0; }
.btn-sm .material-icons { font-size: 16px; color: #667eea; }

.form-group { margin-bottom: 16px; }
.form-group label { display: block; font-size: 13px; font-weight: 600; margin-bottom: 6px; color: #374151; }
.form-group input, .form-group select, .form-group textarea { width: 100%; padding: 10px 14px; border: 1px solid #e2e8f0; border-radius: 8px; font-size: 14px; background: #f8fafc; outline: none; transition: all 0.2s; }
.form-group input:focus, .form-group select:focus, .form-group textarea:focus { border-color: #667eea; background: white; box-shadow: 0 0 0 3px rgba(102,126,234,0.1); }
.field-hint { font-size: 12px; color: #94a3b8; margin-top: 4px; display: block; }

.products-toolbar { display: flex; justify-content: space-between; align-items: center; gap: 16px; margin-bottom: 20px; background: white; padding: 16px; border-radius: 12px; }
.search-box { display: flex; align-items: center; gap: 10px; background: #f8fafc; border-radius: 10px; padding: 10px 16px; flex: 1; max-width: 400px; border: 1px solid transparent; transition: all 0.2s; }
.search-box:focus-within { border-color: #667eea; background: white; }
.search-box .material-icons { color: #94a3b8; font-size: 20px; }
.search-box input { border: none; background: transparent; outline: none; font-size: 14px; width: 100%; }
.search-box button { background: none; border: none; cursor: pointer; padding: 4px; display: flex; border-radius: 50%; }
.search-box button:hover { background: #e2e8f0; }
.toolbar-actions { display: flex; align-items: center; gap: 12px; }
.category-filter { padding: 10px 16px; border-radius: 8px; border: 1px solid #e2e8f0; background: white; font-size: 14px; cursor: pointer; }

.products-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 24px; }
.product-card { background: white; border-radius: 16px; overflow: hidden; box-shadow: 0 1px 3px rgba(0,0,0,0.05); border: 1px solid #f1f5f9; transition: all 0.3s; }
.product-card:hover { transform: translateY(-4px); box-shadow: 0 12px 40px rgba(0,0,0,0.1); }
.card-image { position: relative; height: 180px; background: linear-gradient(135deg, #f0f4ff 0%, #e8f4f8 100%); overflow: hidden; }
.card-image img { width: 100%; height: 100%; object-fit: cover; }
.image-placeholder { display: flex; align-items: center; justify-content: center; height: 100%; }
.image-placeholder .material-icons { font-size: 48px; color: #cbd5e1; }
.card-badge { position: absolute; top: 12px; left: 12px; padding: 6px 12px; border-radius: 20px; font-size: 11px; font-weight: 600; color: white; text-transform: capitalize; }
.card-actions { position: absolute; top: 12px; right: 12px; display: flex; gap: 8px; opacity: 0; transition: opacity 0.2s; }
.product-card:hover .card-actions { opacity: 1; }
.card-actions button { width: 36px; height: 36px; border-radius: 10px; background: white; border: none; cursor: pointer; display: flex; align-items: center; justify-content: center; box-shadow: 0 2px 8px rgba(0,0,0,0.15); }
.card-actions button:hover { transform: scale(1.1); }
.card-actions .material-icons { font-size: 18px; color: #64748b; }
.card-actions .delete-btn:hover { background: #fee2e2; }
.card-actions .delete-btn:hover .material-icons { color: #ef4444; }

.card-content { padding: 16px; }
.card-content h3 { font-size: 15px; font-weight: 700; margin: 0 0 4px; }
.card-content .brand { font-size: 12px; color: #667eea; font-weight: 600; margin: 0 0 12px; }
.card-meta { display: flex; gap: 16px; margin-bottom: 12px; }
.meta-item { display: flex; flex-direction: column; }
.meta-item .label { font-size: 10px; color: #94a3b8; text-transform: uppercase; letter-spacing: 0.5px; }
.meta-item .value { font-size: 16px; font-weight: 700; }
.sku-value { font-size: 12px !important; font-weight: 500; color: #64748b; }

.card-badges { display: flex; flex-wrap: wrap; gap: 6px; }
.stock-badge { padding: 4px 10px; border-radius: 6px; font-size: 11px; font-weight: 600; }
.stock-ok { background: #dcfce7; color: #166534; }
.stock-low { background: #fef3c7; color: #92400e; }
.stock-out { background: #fee2e2; color: #dc2626; }
.supplier-badge { padding: 4px 10px; background: #f1f5f9; border-radius: 6px; font-size: 11px; color: #64748b; }

.loading-state, .empty-state { display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 80px 20px; text-align: center; }
.spinner { width: 40px; height: 40px; border: 3px solid #e2e8f0; border-top-color: #667eea; border-radius: 50%; animation: spin 0.8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
.empty-state .material-icons { font-size: 64px; color: #cbd5e1; margin-bottom: 16px; }
.empty-state h3 { font-size: 18px; margin: 0 0 8px; }
.empty-state p { color: #64748b; margin: 0 0 20px; }

.pagination { display: flex; justify-content: center; align-items: center; gap: 8px; margin-top: 32px; }
.pagination button { min-width: 40px; height: 40px; border-radius: 10px; background: white; border: 1px solid #e2e8f0; font-size: 14px; font-weight: 500; cursor: pointer; display: flex; align-items: center; justify-content: center; }
.pagination button:hover:not(:disabled) { background: #f8fafc; }
.pagination button.active { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; border-color: transparent; }
.pagination button:disabled { opacity: 0.5; cursor: not-allowed; }

.inventory-view h2 { font-size: 20px; font-weight: 700; margin-bottom: 24px; }
.inventory-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 24px; }
.inventory-stats { display: flex; gap: 16px; }
.inv-stat-card { background: white; border-radius: 12px; padding: 16px; display: flex; align-items: center; gap: 12px; box-shadow: 0 1px 3px rgba(0,0,0,0.05); }
.inv-stat-icon { width: 40px; height: 40px; border-radius: 10px; display: flex; align-items: center; justify-content: center; color: white; font-size: 20px; }
.inv-stat-icon.warning { background: linear-gradient(135deg, #ef4444, #dc2626); }
.inv-stat-icon.success { background: linear-gradient(135deg, #10b981, #059669); }
.inv-stat-info { display: flex; flex-direction: column; }
.inv-stat-value { font-size: 20px; font-weight: 700; }
.inv-stat-label { font-size: 12px; color: #64748b; }

.inventory-section { background: white; border-radius: 16px; padding: 24px; margin-bottom: 24px; box-shadow: 0 1px 3px rgba(0,0,0,0.05); }
.inventory-section h3 { font-size: 16px; font-weight: 700; margin-bottom: 16px; }
.inv-loading { display: flex; justify-content: center; padding: 40px; }
.inv-empty { display: flex; flex-direction: column; align-items: center; padding: 40px; color: #64748b; }
.inv-empty .material-icons { font-size: 48px; color: #cbd5e1; margin-bottom: 12px; }
.inv-table { width: 100%; border-collapse: collapse; }
.inv-table th, .inv-table td { padding: 12px; text-align: left; border-bottom: 1px solid #f1f5f9; font-size: 14px; }
.inv-table th { font-weight: 600; color: #64748b; font-size: 12px; text-transform: uppercase; letter-spacing: 0.5px; }
.inv-table tbody tr:hover { background: #f8fafc; }
.type-badge { padding: 4px 8px; border-radius: 4px; font-size: 11px; font-weight: 600; text-transform: capitalize; }
.type-restock { background: #dcfce7; color: #166534; }
.type-sale { background: #fee2e2; color: #dc2626; }
.type-adjustment { background: #fef3c7; color: #92400e; }
.type-return { background: #dbeafe; color: #1e40af; }
.qty-positive { color: #10b981; font-weight: 600; }
.qty-negative { color: #ef4444; font-weight: 600; }

.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.5); backdrop-filter: blur(4px); display: flex; align-items: center; justify-content: center; z-index: 1000; padding: 20px; }
.modal { background: white; border-radius: 20px; width: 100%; max-height: 90vh; overflow: hidden; display: flex; flex-direction: column; box-shadow: 0 25px 50px rgba(0,0,0,0.25); }
.modal-lg { max-width: 800px; }
.modal-sm { max-width: 450px; }
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 20px 24px; border-bottom: 1px solid #f1f5f9; }
.modal-header h2 { font-size: 18px; font-weight: 700; }
.modal-close { background: #f1f5f9; border: none; width: 36px; height: 36px; border-radius: 10px; cursor: pointer; display: flex; align-items: center; justify-content: center; }
.modal-close:hover { background: #e2e8f0; }
.modal-body { padding: 24px; overflow-y: auto; flex: 1; }
.modal-footer { display: flex; justify-content: flex-end; gap: 12px; padding: 16px 24px; border-top: 1px solid #f1f5f9; background: #f8fafc; }

.form-tabs { display: flex; gap: 4px; margin-bottom: 24px; background: #f1f5f9; padding: 4px; border-radius: 12px; }
.form-tab { flex: 1; display: flex; align-items: center; justify-content: center; gap: 8px; padding: 10px 16px; border: none; background: transparent; border-radius: 8px; font-size: 13px; font-weight: 600; color: #64748b; cursor: pointer; transition: all 0.2s; }
.form-tab:hover { color: #1a1a2e; }
.form-tab.active { background: white; color: #667eea; box-shadow: 0 1px 3px rgba(0,0,0,0.1); }
.form-tab .material-icons { font-size: 18px; }

.form-section { margin-bottom: 24px; padding-bottom: 24px; border-bottom: 1px solid #f1f5f9; }
.form-section:last-child { border-bottom: none; margin-bottom: 0; padding-bottom: 0; }
.section-title { font-size: 14px; font-weight: 700; color: #1a1a2e; margin-bottom: 16px; }

.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.form-group.full { grid-column: 1 / -1; }
.input-prefix { display: flex; }
.input-prefix span { padding: 10px 12px; background: #f1f5f9; border: 1px solid #e2e8f0; border-right: none; border-radius: 8px 0 0 8px; font-size: 14px; color: #64748b; }
.input-prefix input { border-radius: 0 8px 8px 0; }
.image-preview { margin-top: 12px; border-radius: 10px; overflow: hidden; max-height: 150px; }
.image-preview img { width: 100%; height: 150px; object-fit: cover; }

.checkbox-grid { display: flex; flex-wrap: wrap; gap: 8px; }
.checkbox-item { display: flex; align-items: center; gap: 6px; padding: 6px 12px; background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 8px; cursor: pointer; font-size: 12px; transition: all 0.2s; }
.checkbox-item:hover { border-color: #cbd5e1; }
.checkbox-item:has(input:checked) { background: #eef2ff; border-color: #667eea; color: #667eea; }
.checkbox-item input { display: none; }

.stock-product-info { display: flex; justify-content: space-between; align-items: center; padding: 12px 16px; background: #f8fafc; border-radius: 10px; margin-bottom: 20px; }
.current-stock { font-size: 14px; color: #64748b; }

@media (max-width: 768px) {
	.sidebar { display: none; }
	.main-content { margin-left: 0; }
	.products-grid { grid-template-columns: 1fr; }
	.products-toolbar { flex-direction: column; }
	.form-grid { grid-template-columns: 1fr; }
	.form-tabs { flex-direction: column; }
}
</style>
