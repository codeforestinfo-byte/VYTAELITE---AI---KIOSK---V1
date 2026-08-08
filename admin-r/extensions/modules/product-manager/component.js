<template>
	<div class="product-manager">
		<div class="pm-header">
			<div class="pm-header-left">
				<h1 class="pm-title">
					<span class="material-icons">inventory_2</span>
					Product Manager
				</h1>
				<p class="pm-subtitle">Manage your supplement catalog</p>
			</div>
			<div class="pm-header-right">
				<button class="pm-btn pm-btn-primary" @click="openCreateModal">
					<span class="material-icons">add</span>
					Add Product
				</button>
				<button class="pm-btn pm-btn-outline" @click="fetchProducts">
					<span class="material-icons">refresh</span>
				</button>
			</div>
		</div>

		<div class="pm-stats">
			<div class="pm-stat-card">
				<div class="pm-stat-icon" style="background: linear-gradient(135deg, #667eea 0%, #764ba2 100%)">
					<span class="material-icons">inventory_2</span>
				</div>
				<div class="pm-stat-content">
					<span class="pm-stat-value">{{ stats.total }}</span>
					<span class="pm-stat-label">Total Products</span>
				</div>
			</div>
			<div class="pm-stat-card">
				<div class="pm-stat-icon" style="background: linear-gradient(135deg, #11998e 0%, #38ef7d 100%)">
					<span class="material-icons">category</span>
				</div>
				<div class="pm-stat-content">
					<span class="pm-stat-value">{{ stats.categories }}</span>
					<span class="pm-stat-label">Categories</span>
				</div>
			</div>
			<div class="pm-stat-card">
				<div class="pm-stat-icon" style="background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%)">
					<span class="material-icons">store</span>
				</div>
				<div class="pm-stat-content">
					<span class="pm-stat-value">{{ stats.brands }}</span>
					<span class="pm-stat-label">Brands</span>
				</div>
			</div>
			<div class="pm-stat-card">
				<div class="pm-stat-icon" style="background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)">
					<span class="material-icons">attach_money</span>
				</div>
				<div class="pm-stat-content">
					<span class="pm-stat-value">${{ stats.avgPrice }}</span>
					<span class="pm-stat-label">Avg Price</span>
				</div>
			</div>
		</div>

		<div class="pm-filters">
			<div class="pm-search-box">
				<span class="material-icons">search</span>
				<input v-model="searchQuery" type="text" placeholder="Search products..." />
				<button v-if="searchQuery" class="pm-search-clear" @click="searchQuery = ''">
					<span class="material-icons">close</span>
				</button>
			</div>
			<div class="pm-filter-actions">
				<div class="pm-view-toggle">
					<button :class="['pm-view-btn', { active: viewMode === 'grid' }]" @click="viewMode = 'grid'">
						<span class="material-icons">grid_view</span>
					</button>
					<button :class="['pm-view-btn', { active: viewMode === 'list' }]" @click="viewMode = 'list'">
						<span class="material-icons">view_list</span>
					</button>
				</div>
				<select v-model="sortBy" class="pm-select">
					<option value="created_at">Newest</option>
					<option value="name">Name</option>
					<option value="price">Price</option>
				</select>
				<button class="pm-btn pm-btn-icon" @click="sortOrder = sortOrder === 'asc' ? 'desc' : 'asc'">
					<span class="material-icons">{{ sortOrder === 'asc' ? 'arrow_upward' : 'arrow_downward' }}</span>
				</button>
			</div>
		</div>

		<div class="pm-categories">
			<button v-for="cat in categories" :key="cat.value"
				:class="['pm-category-tab', { active: selectedCategory === cat.value }]"
				@click="selectedCategory = cat.value">
				<span class="material-icons">{{ cat.icon }}</span>
				{{ cat.label }}
				<span v-if="cat.value !== 'all'" class="pm-category-count">
					{{ products.filter(p => p.category === cat.value).length }}
				</span>
			</button>
		</div>

		<div v-if="loading" class="pm-loading">
			<div class="pm-spinner"></div>
			<p>Loading products...</p>
		</div>

		<div v-else-if="error" class="pm-error">
			<span class="material-icons">error_outline</span>
			<p>{{ error }}</p>
			<button class="pm-btn pm-btn-primary" @click="fetchProducts">Try Again</button>
		</div>

		<div v-else-if="paginatedProducts.length === 0" class="pm-empty">
			<span class="material-icons">inventory_2</span>
			<h3>No products found</h3>
			<p>Try adjusting your search or filter criteria</p>
			<button class="pm-btn pm-btn-primary" @click="openCreateModal">Add Your First Product</button>
		</div>

		<div v-else :class="['pm-products', viewMode]">
			<div v-for="product in paginatedProducts" :key="product.id" class="pm-product-card">
				<div class="pm-product-image">
					<img v-if="product.image_url" :src="product.image_url" :alt="product.name" @error="handleImageError" />
					<div v-else class="pm-product-image-placeholder">
						<span class="material-icons">image</span>
					</div>
					<div class="pm-product-category-badge" :style="{ background: getCategoryColor(product.category) }">
						{{ product.category.replace('_', ' ') }}
					</div>
					<div class="pm-product-actions">
						<button class="pm-action-btn" @click="openEditModal(product)" title="Edit">
							<span class="material-icons">edit</span>
						</button>
						<button class="pm-action-btn" @click="openStockAdjustModal(product)" title="Adjust Stock">
							<span class="material-icons">inventory</span>
						</button>
						<button class="pm-action-btn pm-action-delete" @click="deleteProduct(product.id)" title="Delete">
							<span class="material-icons">delete</span>
						</button>
					</div>
				</div>
				<div class="pm-product-content">
					<h3 class="pm-product-name">{{ product.name }}</h3>
					<p class="pm-product-brand">{{ product.brand }}</p>
					<p class="pm-product-description">{{ product.description }}</p>
					<div class="pm-product-meta">
						<div class="pm-product-price">
							<span class="pm-price-label">Price</span>
							<span class="pm-price-value">{{ formatPrice(product.price) }}</span>
						</div>
						<div v-if="product.sku" class="pm-sku-info">
							<span class="label">SKU</span>
							<span class="value">{{ product.sku }}</span>
						</div>
						<div class="pm-stock-info">
							<span class="label">Stock</span>
							<span :class="['value', 'pm-stock-value', getStockStatusClass(product.stock_quantity, product.reorder_level)]">
								{{ product.stock_quantity }}
							</span>
						</div>
						<div v-if="product.cost_price" class="pm-cost-info">
							<span class="label">Cost</span>
							<span class="value">{{ formatPrice(product.cost_price) }}</span>
						</div>
						<div class="pm-product-servings" v-if="product.attributes?.servings">
							<span class="pm-servings-label">Servings</span>
							<span class="pm-servings-value">{{ product.attributes.servings }}</span>
						</div>
					</div>
					<div class="pm-card-badges">
						<span :class="['pm-stock-badge', getStockStatusClass(product.stock_quantity, product.reorder_level)]">
							{{ getStockStatusText(product.stock_quantity, product.reorder_level) }}
						</span>
						<span v-if="product.supplier" class="pm-supplier-badge">{{ product.supplier }}</span>
					</div>
					<div class="pm-product-tags" v-if="product.attributes?.benefits">
						<span v-for="benefit in (product.attributes.benefits || []).slice(0, 3)" :key="benefit" class="pm-tag">
							{{ benefit.replace('_', ' ') }}
						</span>
						<span v-if="(product.attributes.benefits || []).length > 3" class="pm-tag pm-tag-more">
							+{{ (product.attributes.benefits || []).length - 3 }}
						</span>
					</div>
					<div class="pm-product-dietary" v-if="product.attributes?.dietary_labels">
						<span v-for="label in (product.attributes.dietary_labels || []).slice(0, 2)" :key="label"
							:class="['pm-dietary-badge', `pm-dietary-${label}`]">
							{{ label.replace('_', ' ') }}
						</span>
					</div>
				</div>
			</div>
		</div>

		<div v-if="totalPages > 1" class="pm-pagination">
			<button class="pm-page-btn" :disabled="currentPage === 1" @click="currentPage--">
				<span class="material-icons">chevron_left</span>
			</button>
			<button v-for="page in displayedPages" :key="page"
				:class="['pm-page-btn', { active: page === currentPage }]"
				@click="currentPage = page">
				{{ page }}
			</button>
			<button class="pm-page-btn" :disabled="currentPage === totalPages" @click="currentPage++">
				<span class="material-icons">chevron_right</span>
			</button>
		</div>

		<div v-if="showModal" class="pm-modal-overlay" @click.self="closeModal">
			<div class="pm-modal">
				<div class="pm-modal-header">
					<h2>{{ editingProduct ? 'Edit Product' : 'Create New Product' }}</h2>
					<button class="pm-modal-close" @click="closeModal">
						<span class="material-icons">close</span>
					</button>
				</div>
				<div class="pm-modal-body">
					<form @submit.prevent="handleSubmit">
						<div class="pm-form-grid">
							<div class="pm-form-group pm-form-full">
								<label>Product Name *</label>
								<input v-model="formData.name" type="text" required placeholder="Enter product name" />
							</div>
							<div class="pm-form-group">
								<label>Category *</label>
								<select v-model="formData.category" required>
									<option value="">Select category</option>
									<option v-for="cat in categories.slice(1)" :key="cat.value" :value="cat.value">
										{{ cat.label }}
									</option>
								</select>
							</div>
							<div class="pm-form-group">
								<label>Brand</label>
								<input v-model="formData.brand" type="text" placeholder="Enter brand name" />
							</div>
							<div class="pm-form-group">
								<label>Price *</label>
								<div class="pm-input-with-prefix">
									<span class="pm-input-prefix">$</span>
									<input v-model="formData.price" type="number" step="0.01" min="0" required placeholder="0.00" />
								</div>
							</div>
							<div class="pm-form-group">
								<label>SKU</label>
								<input v-model="formData.sku" type="text" placeholder="e.g., PROTEIN-001" />
							</div>
							<div class="pm-form-group">
								<label>Stock Quantity</label>
								<input v-model="formData.stock_quantity" type="number" min="0" placeholder="0" />
							</div>
							<div class="pm-form-group">
								<label>Reorder Level</label>
								<input v-model="formData.reorder_level" type="number" min="0" placeholder="5" />
							</div>
							<div class="pm-form-group">
								<label>Cost Price</label>
								<div class="pm-input-with-prefix">
									<span class="pm-input-prefix">$</span>
									<input v-model="formData.cost_price" type="number" step="0.01" min="0" placeholder="0.00" />
								</div>
							</div>
							<div class="pm-form-group">
								<label>Supplier</label>
								<input v-model="formData.supplier" type="text" placeholder="Supplier name" />
							</div>
							<div class="pm-form-group">
								<label>Active</label>
								<select v-model="formData.is_active">
									<option :value="true">Yes</option>
									<option :value="false">No</option>
								</select>
							</div>
							<div class="pm-form-group">
								<label>Servings</label>
								<input v-model="formData.servings" type="number" min="1" placeholder="Number of servings" />
							</div>
							<div class="pm-form-group pm-form-full">
								<label>Description</label>
								<textarea v-model="formData.description" rows="3" placeholder="Enter product description"></textarea>
							</div>
							<div class="pm-form-group pm-form-full">
								<label>Image URL</label>
								<input v-model="formData.image_url" type="url" placeholder="https://example.com/image.jpg" />
								<div v-if="formData.image_url" class="pm-image-preview">
									<img :src="formData.image_url" alt="Preview" @error="handlePreviewError" />
								</div>
							</div>
							<div class="pm-form-group pm-form-full">
								<label>Dietary Labels</label>
								<div class="pm-checkbox-group">
									<label v-for="label in dietaryOptions" :key="label" class="pm-checkbox">
										<input type="checkbox" :value="label" v-model="formData.dietary_labels" />
										<span>{{ label.replace('_', ' ') }}</span>
									</label>
								</div>
							</div>
							<div class="pm-form-group pm-form-full">
								<label>Allergens</label>
								<div class="pm-checkbox-group">
									<label v-for="allergen in allergenOptions" :key="allergen" class="pm-checkbox">
										<input type="checkbox" :value="allergen" v-model="formData.allergens" />
										<span>{{ allergen }}</span>
									</label>
								</div>
							</div>
							<div class="pm-form-group pm-form-full">
								<label>Benefits</label>
								<div class="pm-checkbox-group">
									<label v-for="benefit in benefitOptions" :key="benefit" class="pm-checkbox">
										<input type="checkbox" :value="benefit" v-model="formData.benefits" />
										<span>{{ benefit.replace('_', ' ') }}</span>
									</label>
								</div>
							</div>
							<div class="pm-form-group">
								<label>Protein (g)</label>
								<input v-model="formData.protein_g" type="number" step="0.1" min="0" placeholder="0" />
							</div>
							<div class="pm-form-group">
								<label>Caffeine (mg)</label>
								<input v-model="formData.caffeine_mg" type="number" min="0" placeholder="0" />
							</div>
						</div>
						<div class="pm-modal-footer">
							<button type="button" class="pm-btn pm-btn-outline" @click="closeModal">Cancel</button>
							<button type="submit" class="pm-btn pm-btn-primary" :disabled="saving">
								{{ editingProduct ? 'Update Product' : 'Create Product' }}
							</button>
						</div>
					</form>
					</div>
				</div>
			</div>
		</div>

		<div v-if="showStockModal" class="pm-modal-overlay" @click.self="closeStockModal">
			<div class="pm-modal">
				<div class="pm-modal-header">
					<h2>Adjust Stock - {{ stockAdjustProduct?.name }}</h2>
					<button class="pm-modal-close" @click="closeStockModal">
						<span class="material-icons">close</span>
					</button>
				</div>
				<div class="pm-modal-body">
					<form @submit.prevent="handleStockAdjust">
						<div class="pm-form-grid">
							<div class="pm-form-group pm-form-full">
								<label>Current Stock: {{ stockAdjustProduct?.stock_quantity }}</label>
							</div>
							<div class="pm-form-group">
								<label>Transaction Type *</label>
								<select v-model="stockAdjustForm.transaction_type" required>
									<option value="">Select type</option>
									<option value="restock">Restock (Add)</option>
									<option value="sale">Sale (Remove)</option>
									<option value="adjustment">Adjustment</option>
									<option value="return">Return (Add)</option>
								</select>
							</div>
							<div class="pm-form-group">
								<label>Quantity Change *</label>
								<input v-model="stockAdjustForm.quantity_change" type="number" required
									:placeholder="stockAdjustForm.transaction_type === 'sale' ? '-10' : '10'" />
								<small>Use negative for sales/removals</small>
							</div>
							<div class="pm-form-group pm-form-full">
								<label>Reason</label>
								<textarea v-model="stockAdjustForm.reason" rows="2" placeholder="Enter reason for adjustment"></textarea>
							</div>
						</div>
						<div class="pm-modal-footer">
							<button type="button" class="pm-btn pm-btn-outline" @click="closeStockModal">Cancel</button>
							<button type="submit" class="pm-btn pm-btn-primary" :disabled="adjustingStock">
								{{ adjustingStock ? 'Saving...' : 'Save Adjustment' }}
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
import { useApi } from '@directus/extensions-sdk';

const BACKEND_API = 'http://localhost:8000';

export default {
	name: 'ProductManager',
	setup() {
		const api = useApi();

		const products = ref([]);
		const loading = ref(true);
		const error = ref(null);
		const searchQuery = ref('');
		const selectedCategory = ref('all');
		const viewMode = ref('grid');
		const showModal = ref(false);
		const editingProduct = ref(null);
		const sortBy = ref('created_at');
		const sortOrder = ref('desc');
		const currentPage = ref(1);
		const itemsPerPage = ref(12);
		const saving = ref(false);

		// Inventory state
		const showStockModal = ref(false);
		const stockAdjustProduct = ref(null);
		const adjustingStock = ref(false);
		const stockAdjustForm = ref({
			quantity_change: '',
			transaction_type: '',
			reason: '',
		});

		const categories = ref([
			{ value: 'all', label: 'All', icon: 'apps' },
			{ value: 'protein', label: 'Protein', icon: 'fitness_center' },
			{ value: 'creatine', label: 'Creatine', icon: 'bolt' },
			{ value: 'pre_workout', label: 'Pre-Workout', icon: 'flash_on' },
			{ value: 'vitamin', label: 'Vitamins', icon: 'medication' },
			{ value: 'mineral', label: 'Minerals', icon: 'science' },
			{ value: 'amino_acids', label: 'Amino Acids', icon: 'biotech' },
			{ value: 'adaptogen', label: 'Adaptogens', icon: 'spa' },
			{ value: 'nootropic', label: 'Nootropics', icon: 'psychology' },
			{ value: 'electrolytes', label: 'Electrolytes', icon: 'water_drop' },
			{ value: 'sleep_support', label: 'Sleep', icon: 'bedtime' },
			{ value: 'probiotic', label: 'Probiotics', icon: 'bug_report' },
			{ value: 'collagen', label: 'Collagen', icon: 'healing' },
			{ value: 'greens', label: 'Greens', icon: 'eco' },
			{ value: 'fiber', label: 'Fiber', icon: 'grass' },
			{ value: 'omega3', label: 'Omega-3', icon: 'circle' },
			{ value: 'multivitamin', label: 'Multi', icon: 'local_pharmacy' },
		]);

		const formData = ref({
			name: '', description: '', category: '', brand: '', price: '',
			image_url: '', servings: '', protein_g: '', caffeine_mg: '',
			dietary_labels: [], allergens: [], benefits: [],
			sku: '', stock_quantity: 0, reorder_level: 5, cost_price: '',
			supplier: '', is_active: true,
		});

		const dietaryOptions = ['vegan','vegetarian','gluten_free','dairy_free','soy_free','sugar_free','keto','paleo','raw','organic','non_gmo'];
		const allergenOptions = ['milk','eggs','fish','shellfish','tree_nuts','peanuts','wheat','soybeans','sesame'];
		const benefitOptions = ['muscle_building','recovery','weight_management','energy','performance','endurance','strength','focus','sleep','relaxation','stress_relief','immunity','digestive_health','heart_health','brain_health','joint_health','skin_health','bone_health','overall_health','hydration','muscle_relaxation','cognitive_function','mood','metabolism'];

		const filteredProducts = computed(() => {
			let result = [...products.value];
			if (selectedCategory.value !== 'all') {
				result = result.filter(p => p.category === selectedCategory.value);
			}
			if (searchQuery.value) {
				const q = searchQuery.value.toLowerCase();
				result = result.filter(p =>
					p.name.toLowerCase().includes(q) ||
					p.description?.toLowerCase().includes(q) ||
					p.brand?.toLowerCase().includes(q)
				);
			}
			result.sort((a, b) => {
				let aVal = a[sortBy.value], bVal = b[sortBy.value];
				if (sortBy.value === 'price') { aVal = parseFloat(aVal); bVal = parseFloat(bVal); }
				return sortOrder.value === 'asc' ? (aVal > bVal ? 1 : -1) : (aVal < bVal ? 1 : -1);
			});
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
			if (total <= 5) {
				for (let i = 1; i <= total; i++) pages.push(i);
			} else {
				pages.push(1);
				if (current > 3) pages.push('...');
				for (let i = Math.max(2, current - 1); i <= Math.min(total - 1, current + 1); i++) {
					pages.push(i);
				}
				if (current < total - 2) pages.push('...');
				pages.push(total);
			}
			return pages;
		});

		const stats = computed(() => {
			const total = products.value.length;
			const cats = [...new Set(products.value.map(p => p.category))].length;
			const avg = total ? (products.value.reduce((s, p) => s + parseFloat(p.price), 0) / total).toFixed(2) : '0.00';
			const brands = [...new Set(products.value.map(p => p.brand))].length;
			return { total, categories: cats, avgPrice: avg, brands };
		});

		const fetchProducts = async () => {
			try {
				loading.value = true;
				const res = await api.get('/items/products', { params: { fields: ['*'], sort: sortBy.value, limit: -1 } });
				products.value = res.data.data;
			} catch (e) {
				error.value = e.message;
			} finally {
				loading.value = false;
			}
		};

		const deleteProduct = async (id) => {
			if (!confirm('Delete this product?')) return;
			try {
				await api.delete(`/items/products/${id}`);
				products.value = products.value.filter(p => p.id !== id);
			} catch (e) {
				alert('Failed to delete');
			}
		};

		const openCreateModal = () => {
			editingProduct.value = null;
			formData.value = { name:'', description:'', category:'', brand:'', price:'', image_url:'', servings:'', protein_g:'', caffeine_mg:'', dietary_labels:[], allergens:[], benefits:[], sku:'', stock_quantity:0, reorder_level:5, cost_price:'', supplier:'', is_active:true };
			showModal.value = true;
		};

		const openEditModal = (product) => {
			editingProduct.value = product;
			formData.value = {
				name: product.name || '', description: product.description || '', category: product.category || '',
				brand: product.brand || '', price: product.price || '', image_url: product.image_url || '',
				servings: product.attributes?.servings || '', protein_g: product.attributes?.protein_g || '',
				caffeine_mg: product.attributes?.caffeine_mg || '',
				dietary_labels: product.attributes?.dietary_labels || [], allergens: product.attributes?.allergens || [],
				benefits: product.attributes?.benefits || [],
				sku: product.sku || '', stock_quantity: product.stock_quantity || 0,
				reorder_level: product.reorder_level || 5, cost_price: product.cost_price || '',
				supplier: product.supplier || '', is_active: product.is_active !== false,
			};
			showModal.value = true;
		};

		const closeModal = () => { showModal.value = false; editingProduct.value = null; };

		const handleSubmit = async () => {
			saving.value = true;
			const attrs = {
				dietary_labels: formData.value.dietary_labels, allergens: formData.value.allergens,
				benefits: formData.value.benefits, protein_g: parseFloat(formData.value.protein_g) || 0,
				caffeine_mg: parseInt(formData.value.caffeine_mg) || 0, servings: parseInt(formData.value.servings) || 0,
				contains_whey: formData.value.allergens.includes('milk'),
				contains_lactose: formData.value.allergens.includes('milk'), contains_gluten: false,
			};
			const data = {
				name: formData.value.name, description: formData.value.description,
				category: formData.value.category, brand: formData.value.brand,
				price: parseFloat(formData.value.price), image_url: formData.value.image_url, attributes: attrs,
				sku: formData.value.sku || null, stock_quantity: parseInt(formData.value.stock_quantity) || 0,
				reorder_level: parseInt(formData.value.reorder_level) || 5,
				cost_price: formData.value.cost_price ? parseFloat(formData.value.cost_price) : null,
				supplier: formData.value.supplier || null, is_active: formData.value.is_active,
			};
			try {
				if (editingProduct.value) {
					await api.patch(`/items/products/${editingProduct.value.id}`, data);
				} else {
					await api.post('/items/products', data);
				}
				closeModal();
				await fetchProducts();
			} catch (e) {
				alert('Failed to save');
			} finally {
				saving.value = false;
			}
		};

		const formatPrice = (p) => new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(p);

		const getStockStatusClass = (stock, reorderLevel) => {
			if (stock <= 0) return 'pm-stock-out';
			if (stock <= (reorderLevel || 5)) return 'pm-stock-low';
			return 'pm-stock-ok';
		};

		const getStockStatusText = (stock, reorderLevel) => {
			if (stock <= 0) return 'Out of Stock';
			if (stock <= (reorderLevel || 5)) return 'Low Stock';
			return 'In Stock';
		};

		const openStockAdjustModal = (product) => {
			stockAdjustProduct.value = product;
			stockAdjustForm.value = {
				quantity_change: '',
				transaction_type: '',
				reason: '',
			};
			showStockModal.value = true;
		};

		const closeStockModal = () => {
			showStockModal.value = false;
			stockAdjustProduct.value = null;
		};

		const handleStockAdjust = async () => {
			if (!stockAdjustProduct.value || !stockAdjustForm.value.transaction_type) return;
			adjustingStock.value = true;
			try {
				const quantityChange = parseInt(stockAdjustForm.value.quantity_change) || 0;
				const token = api.getAuthHeaders?.()?.Authorization?.replace('Bearer ', '') || '';
				const res = await fetch(`${BACKEND_API}/api/v1/inventory/${stockAdjustProduct.value.id}`, {
					method: 'PATCH',
					headers: {
						'Content-Type': 'application/json',
						'Authorization': `Bearer ${token}`,
					},
					body: JSON.stringify({
						product_id: stockAdjustProduct.value.id,
						quantity_change: quantityChange,
						transaction_type: stockAdjustForm.value.transaction_type,
						reason: stockAdjustForm.value.reason || 'Manual adjustment from admin',
					}),
				});
				if (!res.ok) {
					const err = await res.json();
					throw new Error(err.detail || 'Failed');
				}
				closeStockModal();
				await fetchProducts();
				alert('Stock adjusted successfully');
			} catch (e) {
				alert('Failed to adjust stock: ' + e.message);
			} finally {
				adjustingStock.value = false;
			}
		};

		const getCategoryColor = (c) => {
			const m = { protein:'#10b981', creatine:'#3b82f6', pre_workout:'#f59e0b', vitamin:'#8b5cf6', mineral:'#06b6d4', amino_acids:'#ec4899', adaptogen:'#84cc16', nootropic:'#6366f1', electrolytes:'#0ea5e9', sleep_support:'#64748b', probiotic:'#f97316', collagen:'#d946ef', greens:'#22c55e', fiber:'#a3a3a3', omega3:'#2dd4bf', multivitamin:'#a855f7' };
			return m[c] || '#6b7280';
		};

		const handleImageError = (e) => { e.target.style.display = 'none'; };
		const handlePreviewError = (e) => { e.target.style.display = 'none'; };

		watch(sortBy, () => { currentPage.value = 1; });
		watch(selectedCategory, () => { currentPage.value = 1; });
		watch(searchQuery, () => { currentPage.value = 1; });

		onMounted(fetchProducts);

		return {
			products, loading, error, searchQuery, selectedCategory, viewMode, showModal,
			editingProduct, sortBy, sortOrder, currentPage, saving, categories, formData,
			dietaryOptions, allergenOptions, benefitOptions, filteredProducts, paginatedProducts,
			totalPages, displayedPages, stats, fetchProducts, deleteProduct, openCreateModal,
			openEditModal, closeModal, handleSubmit, formatPrice, getCategoryColor,
			handleImageError, handlePreviewError,
			showStockModal, stockAdjustProduct, adjustingStock, stockAdjustForm,
			openStockAdjustModal, closeStockModal, handleStockAdjust,
			getStockStatusClass, getStockStatusText,
		};
	},
};
</script>

<style scoped>
.product-manager {
	padding: 24px;
	max-width: 1400px;
	margin: 0 auto;
	font-family: 'Inter', -apple-system, BlinkMacSystemFont, sans-serif;
}

.pm-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: 24px;
}

.pm-title {
	display: flex;
	align-items: center;
	gap: 12px;
	font-size: 28px;
	font-weight: 700;
	color: #1a1a2e;
	margin: 0;
}

.pm-title .material-icons {
	font-size: 32px;
	color: #667eea;
}

.pm-subtitle {
	color: #64748b;
	margin: 4px 0 0 44px;
	font-size: 14px;
}

.pm-header-right {
	display: flex;
	gap: 12px;
}

.pm-btn {
	display: inline-flex;
	align-items: center;
	gap: 8px;
	padding: 10px 20px;
	border-radius: 10px;
	font-size: 14px;
	font-weight: 600;
	cursor: pointer;
	transition: all 0.2s ease;
	border: none;
}

.pm-btn-primary {
	background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
	color: white;
	box-shadow: 0 4px 15px rgba(102, 126, 234, 0.4);
}

.pm-btn-primary:hover {
	transform: translateY(-2px);
	box-shadow: 0 6px 20px rgba(102, 126, 234, 0.5);
}

.pm-btn-outline {
	background: white;
	color: #64748b;
	border: 1px solid #e2e8f0;
}

.pm-btn-outline:hover {
	background: #f8fafc;
	border-color: #cbd5e1;
}

.pm-btn-icon {
	padding: 8px;
	background: white;
	border: 1px solid #e2e8f0;
	border-radius: 8px;
	cursor: pointer;
}

.pm-stats {
	display: grid;
	grid-template-columns: repeat(4, 1fr);
	gap: 20px;
	margin-bottom: 24px;
}

.pm-stat-card {
	background: white;
	border-radius: 16px;
	padding: 20px;
	display: flex;
	align-items: center;
	gap: 16px;
	box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
	border: 1px solid #f1f5f9;
}

.pm-stat-icon {
	width: 48px;
	height: 48px;
	border-radius: 12px;
	display: flex;
	align-items: center;
	justify-content: center;
}

.pm-stat-icon .material-icons {
	color: white;
	font-size: 24px;
}

.pm-stat-content {
	display: flex;
	flex-direction: column;
}

.pm-stat-value {
	font-size: 24px;
	font-weight: 700;
	color: #1a1a2e;
}

.pm-stat-label {
	font-size: 13px;
	color: #64748b;
}

.pm-filters {
	display: flex;
	justify-content: space-between;
	align-items: center;
	gap: 16px;
	margin-bottom: 20px;
	background: white;
	padding: 16px;
	border-radius: 12px;
	border: 1px solid #f1f5f9;
}

.pm-search-box {
	display: flex;
	align-items: center;
	gap: 10px;
	background: #f8fafc;
	border-radius: 10px;
	padding: 10px 16px;
	flex: 1;
	max-width: 400px;
	border: 1px solid transparent;
	transition: all 0.2s;
}

.pm-search-box:focus-within {
	border-color: #667eea;
	background: white;
}

.pm-search-box .material-icons {
	color: #94a3b8;
	font-size: 20px;
}

.pm-search-box input {
	border: none;
	background: transparent;
	outline: none;
	font-size: 14px;
	width: 100%;
	color: #1a1a2e;
}

.pm-search-clear {
	background: none;
	border: none;
	cursor: pointer;
	padding: 4px;
	display: flex;
	border-radius: 50%;
}

.pm-search-clear:hover {
	background: #e2e8f0;
}

.pm-filter-actions {
	display: flex;
	align-items: center;
	gap: 12px;
}

.pm-view-toggle {
	display: flex;
	background: #f1f5f9;
	border-radius: 8px;
	padding: 4px;
}

.pm-view-btn {
	background: transparent;
	border: none;
	padding: 8px;
	border-radius: 6px;
	cursor: pointer;
	display: flex;
	transition: all 0.2s;
}

.pm-view-btn.active {
	background: white;
	box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.pm-select {
	padding: 10px 16px;
	border-radius: 8px;
	border: 1px solid #e2e8f0;
	background: white;
	font-size: 14px;
	color: #64748b;
	cursor: pointer;
	outline: none;
}

.pm-categories {
	display: flex;
	gap: 8px;
	margin-bottom: 24px;
	overflow-x: auto;
	padding-bottom: 8px;
}

.pm-category-tab {
	display: flex;
	align-items: center;
	gap: 6px;
	padding: 10px 16px;
	border-radius: 10px;
	background: white;
	border: 1px solid #e2e8f0;
	font-size: 13px;
	font-weight: 500;
	color: #64748b;
	cursor: pointer;
	white-space: nowrap;
	transition: all 0.2s;
}

.pm-category-tab:hover {
	background: #f8fafc;
	border-color: #cbd5e1;
}

.pm-category-tab.active {
	background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
	color: white;
	border-color: transparent;
}

.pm-category-tab .material-icons {
	font-size: 18px;
}

.pm-category-count {
	background: rgba(0, 0, 0, 0.1);
	padding: 2px 8px;
	border-radius: 12px;
	font-size: 11px;
}

.pm-category-tab.active .pm-category-count {
	background: rgba(255, 255, 255, 0.25);
}

.pm-loading, .pm-error, .pm-empty {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	padding: 80px 20px;
	text-align: center;
}

.pm-spinner {
	width: 40px;
	height: 40px;
	border: 3px solid #e2e8f0;
	border-top-color: #667eea;
	border-radius: 50%;
	animation: spin 0.8s linear infinite;
}

@keyframes spin {
	to { transform: rotate(360deg); }
}

.pm-empty .material-icons, .pm-error .material-icons {
	font-size: 64px;
	color: #cbd5e1;
	margin-bottom: 16px;
}

.pm-empty h3, .pm-error h3 {
	font-size: 18px;
	color: #1a1a2e;
	margin: 0 0 8px;
}

.pm-empty p, .pm-error p {
	color: #64748b;
	margin: 0 0 20px;
}

.pm-products.grid {
	display: grid;
	grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
	gap: 24px;
}

.pm-products.list {
	display: flex;
	flex-direction: column;
	gap: 16px;
}

.pm-products.list .pm-product-card {
	display: grid;
	grid-template-columns: 200px 1fr;
}

.pm-products.list .pm-product-image {
	height: 160px;
	border-radius: 12px 0 0 12px;
}

.pm-product-card {
	background: white;
	border-radius: 16px;
	overflow: hidden;
	box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
	border: 1px solid #f1f5f9;
	transition: all 0.3s ease;
}

.pm-product-card:hover {
	transform: translateY(-4px);
	box-shadow: 0 12px 40px rgba(0, 0, 0, 0.1);
}

.pm-product-image {
	position: relative;
	height: 200px;
	background: linear-gradient(135deg, #f0f4ff 0%, #e8f4f8 100%);
	overflow: hidden;
}

.pm-product-image img {
	width: 100%;
	height: 100%;
	object-fit: cover;
}

.pm-product-image-placeholder {
	display: flex;
	align-items: center;
	justify-content: center;
	height: 100%;
}

.pm-product-image-placeholder .material-icons {
	font-size: 48px;
	color: #cbd5e1;
}

.pm-product-category-badge {
	position: absolute;
	top: 12px;
	left: 12px;
	padding: 6px 12px;
	border-radius: 20px;
	font-size: 11px;
	font-weight: 600;
	color: white;
	text-transform: capitalize;
}

.pm-product-actions {
	position: absolute;
	top: 12px;
	right: 12px;
	display: flex;
	gap: 8px;
	opacity: 0;
	transition: opacity 0.2s;
}

.pm-product-card:hover .pm-product-actions {
	opacity: 1;
}

.pm-action-btn {
	width: 36px;
	height: 36px;
	border-radius: 10px;
	background: white;
	border: none;
	cursor: pointer;
	display: flex;
	align-items: center;
	justify-content: center;
	box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
	transition: all 0.2s;
}

.pm-action-btn:hover {
	transform: scale(1.1);
}

.pm-action-btn .material-icons {
	font-size: 18px;
	color: #64748b;
}

.pm-action-delete:hover {
	background: #fee2e2;
}

.pm-action-delete:hover .material-icons {
	color: #ef4444;
}

.pm-product-content {
	padding: 20px;
}

.pm-product-name {
	font-size: 16px;
	font-weight: 700;
	color: #1a1a2e;
	margin: 0 0 4px;
	line-height: 1.3;
}

.pm-product-brand {
	font-size: 13px;
	color: #667eea;
	font-weight: 600;
	margin: 0 0 8px;
}

.pm-product-description {
	font-size: 13px;
	color: #64748b;
	line-height: 1.5;
	margin: 0 0 16px;
	display: -webkit-box;
	-webkit-line-clamp: 2;
	-webkit-box-orient: vertical;
	overflow: hidden;
}

.pm-product-meta {
	display: flex;
	gap: 24px;
	margin-bottom: 12px;
}

.pm-price-label, .pm-servings-label {
	font-size: 11px;
	color: #94a3b8;
	text-transform: uppercase;
	letter-spacing: 0.5px;
}

.pm-price-value {
	display: block;
	font-size: 20px;
	font-weight: 700;
	color: #1a1a2e;
}

.pm-servings-value {
	display: block;
	font-size: 16px;
	font-weight: 600;
	color: #64748b;
}

.pm-product-tags {
	display: flex;
	flex-wrap: wrap;
	gap: 6px;
	margin-bottom: 12px;
}

.pm-tag {
	padding: 4px 10px;
	background: #f1f5f9;
	border-radius: 6px;
	font-size: 11px;
	color: #64748b;
	text-transform: capitalize;
}

.pm-tag-more {
	background: #e2e8f0;
	font-weight: 600;
}

.pm-product-dietary {
	display: flex;
	flex-wrap: wrap;
	gap: 6px;
}

.pm-dietary-badge {
	padding: 4px 10px;
	border-radius: 6px;
	font-size: 11px;
	font-weight: 600;
	text-transform: capitalize;
}

.pm-dietary-vegan { background: #dcfce7; color: #166534; }
.pm-dietary-vegetarian { background: #fef9c3; color: #854d0e; }
.pm-dietary-gluten_free { background: #fef3c7; color: #92400e; }
.pm-dietary-dairy_free { background: #dbeafe; color: #1e40af; }
	.pm-dietary-soy_free { background: #fce7f3; color: #9d174d; }
	.pm-dietary-sugar_free { background: #f3e8ff; color: #6b21a8; }
	.pm-dietary-keto { background: #e0e7ff; color: #3730a3; }
	.pm-dietary-paleo { background: #fed7aa; color: #9a3412; }
	.pm-dietary-raw { background: #d1fae5; color: #065f46; }
	.pm-dietary-organic { background: #bbf7d0; color: #14532d; }

	.pm-stock-badge {
		padding: 4px 10px; border-radius: 6px; font-size: 11px; font-weight: 600; text-transform: capitalize;
	}
	.pm-stock-badge.pm-stock-ok { background: #dcfce7; color: #166534; }
	.pm-stock-badge.pm-stock-low { background: #fef3c7; color: #92400e; }
	.pm-stock-badge.pm-stock-out { background: #fee2e2; color: #dc2626; }
	.pm-stock-value.pm-stock-ok { color: #10b981; }
	.pm-stock-value.pm-stock-low { color: #f59e0b; }
	.pm-stock-value.pm-stock-out { color: #ef4444; }

	.pm-card-badges { display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 12px; }
	.pm-supplier-badge {
		padding: 4px 10px; background: #f1f5f9; border-radius: 6px; font-size: 11px; color: #64748b;
	}

	.pm-sku-info, .pm-stock-info, .pm-cost-info {
		display: flex; flex-direction: column;
	}
	.pm-sku-info .label, .pm-stock-info .label, .pm-cost-info .label {
		font-size: 11px; color: #94a3b8; text-transform: uppercase; letter-spacing: 0.5px; display: block;
	}
	.pm-sku-info .value, .pm-stock-info .value, .pm-cost-info .value {
		font-size: 14px; font-weight: 600; display: block;
	}

	.pm-pagination {
	display: flex;
	justify-content: center;
	align-items: center;
	gap: 8px;
	margin-top: 32px;
}

.pm-page-btn {
	min-width: 40px;
	height: 40px;
	border-radius: 10px;
	background: white;
	border: 1px solid #e2e8f0;
	font-size: 14px;
	font-weight: 500;
	color: #64748b;
	cursor: pointer;
	display: flex;
	align-items: center;
	justify-content: center;
	transition: all 0.2s;
}

.pm-page-btn:hover:not(:disabled) {
	background: #f8fafc;
	border-color: #cbd5e1;
}

.pm-page-btn.active {
	background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
	color: white;
	border-color: transparent;
}

.pm-page-btn:disabled {
	opacity: 0.5;
	cursor: not-allowed;
}

.pm-page-dots {
	color: #94a3b8;
	padding: 0 4px;
}

.pm-modal-overlay {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.5);
	backdrop-filter: blur(4px);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 1000;
	padding: 20px;
}

.pm-modal {
	background: white;
	border-radius: 20px;
	width: 100%;
	max-width: 700px;
	max-height: 90vh;
	overflow: hidden;
	display: flex;
	flex-direction: column;
	box-shadow: 0 25px 50px rgba(0, 0, 0, 0.25);
}

.pm-modal-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	padding: 24px;
	border-bottom: 1px solid #f1f5f9;
}

.pm-modal-header h2 {
	font-size: 20px;
	font-weight: 700;
	color: #1a1a2e;
	margin: 0;
}

.pm-modal-close {
	background: #f1f5f9;
	border: none;
	width: 36px;
	height: 36px;
	border-radius: 10px;
	cursor: pointer;
	display: flex;
	align-items: center;
	justify-content: center;
	transition: all 0.2s;
}

.pm-modal-close:hover {
	background: #e2e8f0;
}

.pm-modal-body {
	padding: 24px;
	overflow-y: auto;
}

.pm-form-grid {
	display: grid;
	grid-template-columns: 1fr 1fr;
	gap: 20px;
}

.pm-form-full {
	grid-column: 1 / -1;
}

.pm-form-group label {
	display: block;
	font-size: 13px;
	font-weight: 600;
	color: #374151;
	margin-bottom: 6px;
}

.pm-form-group input, .pm-form-group select, .pm-form-group textarea {
	width: 100%;
	padding: 12px 16px;
	border: 1px solid #e2e8f0;
	border-radius: 10px;
	font-size: 14px;
	color: #1a1a2e;
	background: #f8fafc;
	transition: all 0.2s;
	outline: none;
}

.pm-form-group input:focus, .pm-form-group select:focus, .pm-form-group textarea:focus {
	border-color: #667eea;
	background: white;
	box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

.pm-input-with-prefix {
	display: flex;
	align-items: center;
}

.pm-input-prefix {
	padding: 12px 12px;
	background: #f1f5f9;
	border: 1px solid #e2e8f0;
	border-right: none;
	border-radius: 10px 0 0 10px;
	font-size: 14px;
	color: #64748b;
	font-weight: 600;
}

.pm-input-with-prefix input {
	border-radius: 0 10px 10px 0;
}

.pm-image-preview {
	margin-top: 12px;
	border-radius: 10px;
	overflow: hidden;
	max-height: 200px;
}

.pm-image-preview img {
	width: 100%;
	height: 200px;
	object-fit: cover;
}

.pm-checkbox-group {
	display: flex;
	flex-wrap: wrap;
	gap: 10px;
}

.pm-checkbox {
	display: flex;
	align-items: center;
	gap: 6px;
	padding: 6px 12px;
	background: #f8fafc;
	border: 1px solid #e2e8f0;
	border-radius: 8px;
	cursor: pointer;
	font-size: 12px;
	color: #64748b;
	transition: all 0.2s;
}

.pm-checkbox:hover {
	border-color: #cbd5e1;
}

.pm-checkbox:has(input:checked) {
	background: #eef2ff;
	border-color: #667eea;
	color: #667eea;
}

.pm-checkbox input {
	display: none;
}

.pm-modal-footer {
	display: flex;
	justify-content: flex-end;
	gap: 12px;
	padding: 20px 24px;
	border-top: 1px solid #f1f5f9;
	background: #f8fafc;
}

@media (max-width: 768px) {
	.pm-stats {
		grid-template-columns: repeat(2, 1fr);
	}
	.pm-filters {
		flex-direction: column;
	}
	.pm-search-box {
		max-width: 100%;
	}
	.pm-form-grid {
		grid-template-columns: 1fr;
	}
}
</style>