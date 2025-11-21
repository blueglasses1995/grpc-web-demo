/**
 * TypeScript gRPC Service - Chat Service
 * Demonstrates Bidirectional Streaming RPC pattern
 */

import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import path from 'path';
import { ChatServiceServer } from './server/chat-service';

const PORT = process.env.PORT || '50053';
const PROTO_PATH = path.join(__dirname, '../../../proto/chat.proto');

async function main() {
  console.log('Starting TypeScript gRPC server...');

  // Load proto definition
  const packageDefinition = protoLoader.loadSync(PROTO_PATH, {
    keepCase: true,
    longs: String,
    enums: String,
    defaults: true,
    oneofs: true,
  });

  const protoDescriptor = grpc.loadPackageDefinition(packageDefinition) as any;
  const chatProto = protoDescriptor.example.chat.v1;

  // Create gRPC server
  const server = new grpc.Server({
    'grpc.max_send_message_length': 50 * 1024 * 1024,
    'grpc.max_receive_message_length': 50 * 1024 * 1024,
  });

  // Register service
  const chatService = new ChatServiceServer();
  server.addService(chatProto.ChatService.service, {
    Chat: chatService.chat.bind(chatService),
    ListRooms: chatService.listRooms.bind(chatService),
    CreateRoom: chatService.createRoom.bind(chatService),
    JoinRoom: chatService.joinRoom.bind(chatService),
    GetChatHistory: chatService.getChatHistory.bind(chatService),
  });

  // Start server
  server.bindAsync(
    `0.0.0.0:${PORT}`,
    grpc.ServerCredentials.createInsecure(),
    (err, port) => {
      if (err) {
        console.error('Failed to start server:', err);
        process.exit(1);
      }

      console.log(`TypeScript gRPC server listening on port ${port}`);
      server.start();
    }
  );

  // Graceful shutdown
  const shutdown = () => {
    console.log('Shutting down gRPC server...');
    server.tryShutdown((err) => {
      if (err) {
        console.error('Error during shutdown:', err);
        process.exit(1);
      }
      console.log('Server shut down gracefully');
      process.exit(0);
    });
  };

  process.on('SIGTERM', shutdown);
  process.on('SIGINT', shutdown);
}

main().catch((err) => {
  console.error('Fatal error:', err);
  process.exit(1);
});
