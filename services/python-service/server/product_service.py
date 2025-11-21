"""
Product Service Implementation
Demonstrates Server Streaming RPC, Error Handling, and Compression
"""

import logging
import time
from datetime import datetime
from typing import Iterator
import grpc

# Generated protobuf imports (will be generated)
# from gen.python.product.v1 import product_pb2
# from gen.python.product.v1 import product_pb2_grpc


logger = logging.getLogger(__name__)


class ProductServicer:  # (product_pb2_grpc.ProductServiceServicer):
    """Product service implementation"""

    def __init__(self):
        """Initialize the service with sample data"""
        self.products = self._create_sample_products()
        self.next_id = len(self.products) + 1

    def _create_sample_products(self):
        """Create sample product data"""
        # This would use product_pb2 after generation
        return {
            1: {
                'id': 1,
                'name': 'Laptop Pro 15',
                'description': 'High-performance laptop with 15-inch display',
                'price': 1299.99,
                'stock': 50,
                'category': 1,  # ELECTRONICS
                'tags': ['laptop', 'computer', 'professional'],
                'image_urls': ['https://example.com/laptop1.jpg'],
                'status': 1,  # AVAILABLE
                'seller': {'id': 1, 'name': 'TechStore', 'rating': 4.5},
            },
            2: {
                'id': 2,
                'name': 'Wireless Mouse',
                'description': 'Ergonomic wireless mouse with precision tracking',
                'price': 29.99,
                'stock': 200,
                'category': 1,  # ELECTRONICS
                'tags': ['mouse', 'wireless', 'accessory'],
                'image_urls': ['https://example.com/mouse1.jpg'],
                'status': 1,  # AVAILABLE
                'seller': {'id': 1, 'name': 'TechStore', 'rating': 4.5},
            },
            3: {
                'id': 3,
                'name': 'Programming Book Bundle',
                'description': 'Complete guide to modern programming',
                'price': 49.99,
                'stock': 0,
                'category': 3,  # BOOKS
                'tags': ['book', 'programming', 'education'],
                'image_urls': ['https://example.com/book1.jpg'],
                'status': 2,  # OUT_OF_STOCK
                'seller': {'id': 2, 'name': 'BookWorld', 'rating': 4.8},
            },
            4: {
                'id': 4,
                'name': 'Mechanical Keyboard',
                'description': 'RGB mechanical gaming keyboard',
                'price': 149.99,
                'stock': 75,
                'category': 1,  # ELECTRONICS
                'tags': ['keyboard', 'gaming', 'rgb'],
                'image_urls': ['https://example.com/keyboard1.jpg'],
                'status': 1,  # AVAILABLE
                'seller': {'id': 1, 'name': 'TechStore', 'rating': 4.5},
            },
            5: {
                'id': 5,
                'name': 'Desk Lamp',
                'description': 'Adjustable LED desk lamp',
                'price': 34.99,
                'stock': 120,
                'category': 4,  # HOME
                'tags': ['lamp', 'led', 'desk'],
                'image_urls': ['https://example.com/lamp1.jpg'],
                'status': 1,  # AVAILABLE
                'seller': {'id': 3, 'name': 'HomeGoods', 'rating': 4.3},
            },
        }

    def GetProduct(self, request, context):
        """Get a single product (Unary RPC)"""
        product_id = request.product_id

        logger.info(f'GetProduct called for ID: {product_id}')

        # Validation
        if product_id <= 0:
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                'product_id must be positive'
            )

        # Find product
        product = self.products.get(product_id)
        if not product:
            context.abort(
                grpc.StatusCode.NOT_FOUND,
                f'Product with id {product_id} not found'
            )

        # Convert dict to protobuf message
        # return self._dict_to_product_pb(product)
        logger.info(f'Product found: {product["name"]}')
        return product  # Placeholder

    def ListProducts(self, request, context):
        """List products with streaming (Server Streaming RPC)"""
        logger.info('ListProducts called (Server Streaming)')

        # Apply filters
        filtered_products = []
        for product in self.products.values():
            # Category filter
            if request.category and product['category'] != request.category:
                continue

            # Price range filter
            if request.min_price > 0 and product['price'] < request.min_price:
                continue
            if request.max_price > 0 and product['price'] > request.max_price:
                continue

            # Stock filter
            if request.in_stock_only and product['stock'] <= 0:
                continue

            filtered_products.append(product)

        # Sort products
        if request.sort_order == 1:  # PRICE_ASC
            filtered_products.sort(key=lambda p: p['price'])
        elif request.sort_order == 2:  # PRICE_DESC
            filtered_products.sort(key=lambda p: p['price'], reverse=True)
        elif request.sort_order == 3:  # NEWEST
            filtered_products.sort(key=lambda p: p['id'], reverse=True)

        # Apply limit
        if request.limit > 0:
            filtered_products = filtered_products[:request.limit]

        logger.info(f'Streaming {len(filtered_products)} products')

        # Stream products
        for i, product in enumerate(filtered_products):
            # Check if client cancelled
            if context.is_active():
                logger.info(f'Streaming product {i+1}/{len(filtered_products)}: {product["name"]}')

                # Simulate processing delay
                time.sleep(0.1)

                # yield self._dict_to_product_pb(product)
                yield product  # Placeholder
            else:
                logger.warning('Client cancelled the stream')
                break

        logger.info('Finished streaming products')

    def SearchProducts(self, request, context):
        """Search products by query (Server Streaming RPC)"""
        query = request.query.lower()
        logger.info(f'SearchProducts called with query: {query}')

        if not query:
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                'query cannot be empty'
            )

        # Search in name, description, and tags
        matched_products = []
        for product in self.products.values():
            if (query in product['name'].lower() or
                query in product['description'].lower() or
                any(query in tag.lower() for tag in product['tags'])):

                # Category filter
                if request.category and product['category'] != request.category:
                    continue

                matched_products.append(product)

        # Apply limit
        if request.limit > 0:
            matched_products = matched_products[:request.limit]

        logger.info(f'Found {len(matched_products)} matching products')

        # Stream results
        for product in matched_products:
            if context.is_active():
                time.sleep(0.05)  # Simulate processing
                # yield self._dict_to_product_pb(product)
                yield product  # Placeholder
            else:
                break

    def CreateProduct(self, request, context):
        """Create a new product (Unary RPC)"""
        logger.info(f'CreateProduct called: {request.name}')

        # Validation
        if not request.name:
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                'name is required'
            )
        if request.price <= 0:
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                'price must be positive'
            )
        if request.stock < 0:
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                'stock cannot be negative'
            )

        # Create new product
        new_product = {
            'id': self.next_id,
            'name': request.name,
            'description': request.description,
            'price': request.price,
            'stock': request.stock,
            'category': request.category,
            'tags': list(request.tags),
            'image_urls': list(request.image_urls),
            'status': 1 if request.stock > 0 else 2,
            'seller': {'id': request.seller_id, 'name': 'Seller', 'rating': 0.0},
        }

        self.products[self.next_id] = new_product
        self.next_id += 1

        logger.info(f'Created product: {new_product["name"]} (ID: {new_product["id"]})')

        # return self._dict_to_product_pb(new_product)
        return new_product  # Placeholder

    def UpdateProduct(self, request, context):
        """Update an existing product (Unary RPC)"""
        product_id = request.product_id

        logger.info(f'UpdateProduct called for ID: {product_id}')

        if product_id <= 0:
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                'product_id must be positive'
            )

        product = self.products.get(product_id)
        if not product:
            context.abort(
                grpc.StatusCode.NOT_FOUND,
                f'Product with id {product_id} not found'
            )

        # Update fields
        if request.name:
            product['name'] = request.name
        if request.description:
            product['description'] = request.description
        if request.price > 0:
            product['price'] = request.price
        if request.category:
            product['category'] = request.category
        if request.tags:
            product['tags'] = list(request.tags)
        if request.status:
            product['status'] = request.status

        logger.info(f'Updated product: {product["name"]}')

        # return self._dict_to_product_pb(product)
        return product  # Placeholder

    def UpdateStock(self, request, context):
        """Update product stock (Unary RPC)"""
        product_id = request.product_id
        delta = request.stock_delta

        logger.info(f'UpdateStock called for ID: {product_id}, delta: {delta}')

        product = self.products.get(product_id)
        if not product:
            context.abort(
                grpc.StatusCode.NOT_FOUND,
                f'Product with id {product_id} not found'
            )

        # Update stock
        new_stock = product['stock'] + delta
        if new_stock < 0:
            context.abort(
                grpc.StatusCode.FAILED_PRECONDITION,
                f'Insufficient stock. Current: {product["stock"]}, requested: {-delta}'
            )

        product['stock'] = new_stock
        product['status'] = 1 if new_stock > 0 else 2

        logger.info(f'Updated stock for {product["name"]}: {new_stock}')

        # return self._dict_to_product_pb(product)
        return product  # Placeholder

    def _dict_to_product_pb(self, product_dict):
        """Convert dict to Product protobuf message"""
        # This will be implemented after proto generation
        # return product_pb2.Product(
        #     id=product_dict['id'],
        #     name=product_dict['name'],
        #     ...
        # )
        pass
