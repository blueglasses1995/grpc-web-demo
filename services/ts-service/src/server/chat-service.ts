/**
 * Chat Service Implementation
 * Demonstrates Bidirectional Streaming RPC, Metadata, and Real-time Communication
 */

import * as grpc from '@grpc/grpc-js';
import { v4 as uuidv4 } from 'uuid';

interface ChatMessage {
  message_id: string;
  room_id: number;
  user_id: number;
  username: string;
  content: string;
  type: number;
  timestamp: { seconds: number; nanos: number };
  metadata: { [key: string]: string };
}

interface ChatRoom {
  room_id: number;
  name: string;
  description: string;
  member_count: number;
  type: number;
  created_at: { seconds: number; nanos: number };
  creator_id: number;
}

interface RoomParticipants {
  streams: Set<grpc.ServerDuplexStream<ChatMessage, ChatMessage>>;
  users: Map<number, string>;
}

export class ChatServiceServer {
  private rooms: Map<number, ChatRoom>;
  private roomParticipants: Map<number, RoomParticipants>;
  private chatHistory: Map<number, ChatMessage[]>;
  private nextRoomId: number;

  constructor() {
    this.rooms = new Map();
    this.roomParticipants = new Map();
    this.chatHistory = new Map();
    this.nextRoomId = 1;

    // Create default rooms
    this.seedRooms();
  }

  private seedRooms(): void {
    const now = this.getCurrentTimestamp();

    const defaultRooms: ChatRoom[] = [
      {
        room_id: 1,
        name: 'General',
        description: 'General discussion room',
        member_count: 0,
        type: 1, // PUBLIC
        created_at: now,
        creator_id: 1,
      },
      {
        room_id: 2,
        name: 'Tech Talk',
        description: 'Technology discussions',
        member_count: 0,
        type: 1, // PUBLIC
        created_at: now,
        creator_id: 1,
      },
      {
        room_id: 3,
        name: 'Random',
        description: 'Random conversations',
        member_count: 0,
        type: 1, // PUBLIC
        created_at: now,
        creator_id: 1,
      },
    ];

    defaultRooms.forEach((room) => {
      this.rooms.set(room.room_id, room);
      this.roomParticipants.set(room.room_id, {
        streams: new Set(),
        users: new Map(),
      });
      this.chatHistory.set(room.room_id, []);
    });

    this.nextRoomId = 4;
  }

  private getCurrentTimestamp() {
    const now = new Date();
    return {
      seconds: Math.floor(now.getTime() / 1000),
      nanos: (now.getTime() % 1000) * 1000000,
    };
  }

  /**
   * Bidirectional Streaming RPC - Real-time Chat
   */
  chat(call: grpc.ServerDuplexStream<ChatMessage, ChatMessage>): void {
    console.log('[Chat] New bidirectional stream established');

    let currentRoomId: number | null = null;
    let currentUserId: number | null = null;
    let currentUsername: string | null = null;

    // Handle incoming messages from client
    call.on('data', (message: ChatMessage) => {
      console.log(
        `[Chat] Received message from ${message.username} in room ${message.room_id}: ${message.content}`
      );

      // Store current user info
      if (!currentRoomId) {
        currentRoomId = message.room_id;
        currentUserId = message.user_id;
        currentUsername = message.username;

        // Add to room participants
        const participants = this.roomParticipants.get(message.room_id);
        if (participants) {
          participants.streams.add(call);
          participants.users.set(message.user_id, message.username);

          // Update member count
          const room = this.rooms.get(message.room_id);
          if (room) {
            room.member_count = participants.users.size;
          }

          // Send join notification
          const joinMessage: ChatMessage = {
            message_id: uuidv4(),
            room_id: message.room_id,
            user_id: 0,
            username: 'System',
            content: `${message.username} joined the room`,
            type: 5, // JOIN
            timestamp: this.getCurrentTimestamp(),
            metadata: {},
          };

          this.broadcastToRoom(message.room_id, joinMessage);
        }
      }

      // Validate room exists
      const room = this.rooms.get(message.room_id);
      if (!room) {
        call.emit('error', {
          code: grpc.status.NOT_FOUND,
          message: `Room ${message.room_id} not found`,
        });
        return;
      }

      // Add message ID and timestamp if not present
      const completeMessage: ChatMessage = {
        ...message,
        message_id: message.message_id || uuidv4(),
        timestamp: message.timestamp || this.getCurrentTimestamp(),
      };

      // Store in history
      const history = this.chatHistory.get(message.room_id);
      if (history) {
        history.push(completeMessage);

        // Keep last 100 messages
        if (history.length > 100) {
          history.shift();
        }
      }

      // Broadcast to all participants in the room
      this.broadcastToRoom(message.room_id, completeMessage);
    });

    // Handle client disconnect
    call.on('end', () => {
      console.log('[Chat] Client ended stream');

      if (currentRoomId && currentUserId && currentUsername) {
        const participants = this.roomParticipants.get(currentRoomId);
        if (participants) {
          participants.streams.delete(call);
          participants.users.delete(currentUserId);

          // Update member count
          const room = this.rooms.get(currentRoomId);
          if (room) {
            room.member_count = participants.users.size;
          }

          // Send leave notification
          const leaveMessage: ChatMessage = {
            message_id: uuidv4(),
            room_id: currentRoomId,
            user_id: 0,
            username: 'System',
            content: `${currentUsername} left the room`,
            type: 6, // LEAVE
            timestamp: this.getCurrentTimestamp(),
            metadata: {},
          };

          this.broadcastToRoom(currentRoomId, leaveMessage);
        }
      }

      call.end();
    });

    call.on('error', (error) => {
      console.error('[Chat] Stream error:', error);
    });
  }

  /**
   * Broadcast message to all participants in a room
   */
  private broadcastToRoom(roomId: number, message: ChatMessage): void {
    const participants = this.roomParticipants.get(roomId);
    if (!participants) {
      return;
    }

    participants.streams.forEach((stream) => {
      try {
        stream.write(message);
      } catch (error) {
        console.error('[Chat] Error broadcasting message:', error);
      }
    });
  }

  /**
   * List available chat rooms
   */
  listRooms(
    call: grpc.ServerUnaryCall<any, any>,
    callback: grpc.sendUnaryData<any>
  ): void {
    console.log('[ListRooms] Called');

    const request = call.request;
    const roomType = request.type || 0;
    const pageSize = request.page_size || 10;
    const page = request.page || 1;

    // Filter rooms
    let filteredRooms = Array.from(this.rooms.values());

    if (roomType !== 0) {
      filteredRooms = filteredRooms.filter((room) => room.type === roomType);
    }

    const totalCount = filteredRooms.length;

    // Pagination
    const start = (page - 1) * pageSize;
    const end = start + pageSize;
    const paginatedRooms = filteredRooms.slice(start, end);

    callback(null, {
      rooms: paginatedRooms,
      total_count: totalCount,
    });
  }

  /**
   * Create a new chat room
   */
  createRoom(
    call: grpc.ServerUnaryCall<any, any>,
    callback: grpc.sendUnaryData<any>
  ): void {
    const request = call.request;

    console.log(`[CreateRoom] Creating room: ${request.name}`);

    // Validation
    if (!request.name) {
      callback({
        code: grpc.status.INVALID_ARGUMENT,
        message: 'name is required',
      });
      return;
    }

    // Create new room
    const newRoom: ChatRoom = {
      room_id: this.nextRoomId++,
      name: request.name,
      description: request.description || '',
      member_count: 0,
      type: request.type || 1,
      created_at: this.getCurrentTimestamp(),
      creator_id: request.creator_id,
    };

    this.rooms.set(newRoom.room_id, newRoom);
    this.roomParticipants.set(newRoom.room_id, {
      streams: new Set(),
      users: new Map(),
    });
    this.chatHistory.set(newRoom.room_id, []);

    console.log(`[CreateRoom] Created room: ${newRoom.name} (ID: ${newRoom.room_id})`);

    callback(null, newRoom);
  }

  /**
   * Join a room and receive messages (Server Streaming)
   */
  joinRoom(call: grpc.ServerWritableStream<any, ChatMessage>): void {
    const request = call.request;
    const roomId = request.room_id;
    const userId = request.user_id;

    console.log(`[JoinRoom] User ${userId} joining room ${roomId}`);

    // Validate room
    const room = this.rooms.get(roomId);
    if (!room) {
      call.emit('error', {
        code: grpc.status.NOT_FOUND,
        message: `Room ${roomId} not found`,
      });
      return;
    }

    // Add to participants (for server streaming)
    const participants = this.roomParticipants.get(roomId);
    if (participants) {
      participants.streams.add(call as any);
      room.member_count = participants.streams.size;
    }

    // Send existing messages
    const history = this.chatHistory.get(roomId) || [];
    history.forEach((message) => {
      call.write(message);
    });

    // Handle disconnect
    call.on('cancelled', () => {
      console.log(`[JoinRoom] User ${userId} left room ${roomId}`);
      if (participants) {
        participants.streams.delete(call as any);
        room.member_count = participants.streams.size;
      }
    });
  }

  /**
   * Get chat history for a room
   */
  getChatHistory(
    call: grpc.ServerUnaryCall<any, any>,
    callback: grpc.sendUnaryData<any>
  ): void {
    const request = call.request;
    const roomId = request.room_id;
    const limit = request.limit || 50;

    console.log(`[GetChatHistory] Room ${roomId}, limit ${limit}`);

    const room = this.rooms.get(roomId);
    if (!room) {
      callback({
        code: grpc.status.NOT_FOUND,
        message: `Room ${roomId} not found`,
      });
      return;
    }

    const history = this.chatHistory.get(roomId) || [];
    const messages = history.slice(-limit);

    callback(null, {
      messages,
      has_more: history.length > limit,
    });
  }
}
