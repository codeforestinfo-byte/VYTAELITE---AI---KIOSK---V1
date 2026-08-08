import { defineModule } from '@directus/extensions-sdk';
import Component from './component.js';

export default defineModule({
	id: 'product-manager',
	name: 'Product Manager',
	icon: 'inventory_2',
	routes: [
		{
			path: '',
			component: Component,
			name: 'product-manager',
		},
	],
});