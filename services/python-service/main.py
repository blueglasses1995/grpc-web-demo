#!/usr/bin/env python3
"""
Python gRPC Service - Product Service
Demonstrates Server Streaming RPC pattern
"""

import logging
import signal
import sys
from concurrent import futures
import grpc
from grpc_reflection.v1alpha import reflection
from grpc_health.v1 import health
from grpc_health.v1 import health_pb2
from grpc_health.v1 import health_pb2_grpc

from server.product_service import ProductServicer

# Generated protobuf imports (will be generated)
# from gen.python.product.v1 import product_pb2
# from gen.python.product.v1 import product_pb2_grpc


def serve():
    """Start the gRPC server"""

    # Configure logging
    logging.basicConfig(
        level=logging.INFO,
        format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
    )
    logger = logging.getLogger(__name__)

    # Create server with thread pool
    server = grpc.server(
        futures.ThreadPoolExecutor(max_workers=10),
        options=[
            ('grpc.max_send_message_length', 50 * 1024 * 1024),
            ('grpc.max_receive_message_length', 50 * 1024 * 1024),
        ]
    )

    # Register services
    # Note: Uncomment after proto generation
    # product_servicer = ProductServicer()
    # product_pb2_grpc.add_ProductServiceServicer_to_server(product_servicer, server)

    # Health check service
    health_servicer = health.HealthServicer()
    health_pb2_grpc.add_HealthServicer_to_server(health_servicer, server)
    health_servicer.set('', health_pb2.HealthCheckResponse.SERVING)
    # health_servicer.set('example.product.v1.ProductService', health_pb2.HealthCheckResponse.SERVING)

    # Enable reflection for grpcurl
    SERVICE_NAMES = (
        # product_pb2.DESCRIPTOR.services_by_name['ProductService'].full_name,
        health_pb2.DESCRIPTOR.services_by_name['Health'].full_name,
        reflection.SERVICE_NAME,
    )
    reflection.enable_server_reflection(SERVICE_NAMES, server)

    # Start server
    port = '50052'
    server.add_insecure_port(f'[::]:{port}')
    server.start()

    logger.info(f'Python gRPC server listening on port {port}')

    # Graceful shutdown handler
    def handle_sigterm(*_):
        logger.info('Received shutdown signal')
        all_rpcs_done_event = server.stop(grace=5)
        all_rpcs_done_event.wait(5)
        logger.info('Server stopped gracefully')
        sys.exit(0)

    signal.signal(signal.SIGTERM, handle_sigterm)
    signal.signal(signal.SIGINT, handle_sigterm)

    # Wait for termination
    server.wait_for_termination()


if __name__ == '__main__':
    serve()
