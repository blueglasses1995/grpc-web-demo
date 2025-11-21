package server

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	userv1 "github.com/blueglasses1995/grpc-web-demo/gen/go/user/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// UserServer implements UserServiceServer
type UserServer struct {
	userv1.UnimplementedUserServiceServer
	mu    sync.RWMutex
	users map[int32]*userv1.User
	nextID int32
}

// NewUserServer creates a new UserServer instance
func NewUserServer() *UserServer {
	s := &UserServer{
		users:  make(map[int32]*userv1.User),
		nextID: 1,
	}

	// 初期データ
	s.seedData()

	return s
}

// seedData creates initial test data
func (s *UserServer) seedData() {
	now := timestamppb.Now()

	testUsers := []*userv1.User{
		{
			Id:        1,
			Username:  "admin",
			Email:     "admin@example.com",
			FullName:  "Admin User",
			Status:    userv1.UserStatus_USER_STATUS_ACTIVE,
			Role:      userv1.UserRole_USER_ROLE_ADMIN,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			Id:        2,
			Username:  "john_doe",
			Email:     "john@example.com",
			FullName:  "John Doe",
			Status:    userv1.UserStatus_USER_STATUS_ACTIVE,
			Role:      userv1.UserRole_USER_ROLE_USER,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			Id:        3,
			Username:  "jane_smith",
			Email:     "jane@example.com",
			FullName:  "Jane Smith",
			Status:    userv1.UserStatus_USER_STATUS_ACTIVE,
			Role:      userv1.UserRole_USER_ROLE_MODERATOR,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	for _, user := range testUsers {
		s.users[user.Id] = user
		if user.Id >= s.nextID {
			s.nextID = user.Id + 1
		}
	}
}

// GetUser retrieves a user by ID
func (s *UserServer) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.User, error) {
	// コンテキストキャンセルチェック
	select {
	case <-ctx.Done():
		return nil, status.Error(codes.Canceled, "request canceled")
	default:
	}

	// バリデーション
	if req.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id must be positive")
	}

	// メタデータ取得（デモ用）
	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		if requestID := md.Get("request-id"); len(requestID) > 0 {
			log.Printf("Processing request ID: %s", requestID[0])
		}
	}

	// ユーザー検索
	s.mu.RLock()
	user, exists := s.users[req.UserId]
	s.mu.RUnlock()

	if !exists {
		return nil, status.Errorf(codes.NotFound, "user with id %d not found", req.UserId)
	}

	// レスポンスヘッダー設定
	header := metadata.Pairs("response-time", time.Now().Format(time.RFC3339))
	if err := metadata.SendHeader(ctx, header); err != nil {
		log.Printf("Failed to send header: %v", err)
	}

	return user, nil
}

// ListUsers retrieves a paginated list of users
func (s *UserServer) ListUsers(ctx context.Context, req *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	// デフォルト値設定
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// フィルタリング
	var filteredUsers []*userv1.User
	for _, user := range s.users {
		// ステータスフィルタ
		if req.Status != userv1.UserStatus_USER_STATUS_UNSPECIFIED && user.Status != req.Status {
			continue
		}
		filteredUsers = append(filteredUsers, user)
	}

	totalCount := int32(len(filteredUsers))

	// ページング
	start := (page - 1) * pageSize
	end := start + pageSize

	if start >= totalCount {
		return &userv1.ListUsersResponse{
			Users:      []*userv1.User{},
			TotalCount: totalCount,
			Page:       page,
			PageSize:   pageSize,
		}, nil
	}

	if end > totalCount {
		end = totalCount
	}

	return &userv1.ListUsersResponse{
		Users:      filteredUsers[start:end],
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

// CreateUser creates a new user
func (s *UserServer) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.User, error) {
	// バリデーション
	if req.Username == "" {
		return nil, status.Error(codes.InvalidArgument, "username is required")
	}
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if len(req.Password) < 8 {
		return nil, status.Error(codes.InvalidArgument, "password must be at least 8 characters")
	}

	// メールフォーマット簡易チェック
	if !contains(req.Email, "@") {
		return nil, status.Error(codes.InvalidArgument, "invalid email format")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// ユーザー名重複チェック
	for _, user := range s.users {
		if user.Username == req.Username {
			return nil, status.Errorf(codes.AlreadyExists, "username %s already exists", req.Username)
		}
		if user.Email == req.Email {
			return nil, status.Errorf(codes.AlreadyExists, "email %s already exists", req.Email)
		}
	}

	// 新規ユーザー作成
	now := timestamppb.Now()
	user := &userv1.User{
		Id:        s.nextID,
		Username:  req.Username,
		Email:     req.Email,
		FullName:  req.FullName,
		Status:    userv1.UserStatus_USER_STATUS_ACTIVE,
		Role:      req.Role,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.users[s.nextID] = user
	s.nextID++

	log.Printf("Created user: %s (ID: %d)", user.Username, user.Id)

	return user, nil
}

// UpdateUser updates an existing user
func (s *UserServer) UpdateUser(ctx context.Context, req *userv1.UpdateUserRequest) (*userv1.User, error) {
	if req.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id must be positive")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[req.UserId]
	if !exists {
		return nil, status.Errorf(codes.NotFound, "user with id %d not found", req.UserId)
	}

	// 更新
	if req.Email != "" {
		// メール重複チェック
		for _, u := range s.users {
			if u.Id != req.UserId && u.Email == req.Email {
				return nil, status.Errorf(codes.AlreadyExists, "email %s already exists", req.Email)
			}
		}
		user.Email = req.Email
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}

	if req.Status != userv1.UserStatus_USER_STATUS_UNSPECIFIED {
		user.Status = req.Status
	}

	if req.Role != userv1.UserRole_USER_ROLE_UNSPECIFIED {
		user.Role = req.Role
	}

	user.UpdatedAt = timestamppb.Now()

	log.Printf("Updated user: %s (ID: %d)", user.Username, user.Id)

	return user, nil
}

// DeleteUser deletes a user
func (s *UserServer) DeleteUser(ctx context.Context, req *userv1.DeleteUserRequest) (*emptypb.Empty, error) {
	if req.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id must be positive")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[req.UserId]; !exists {
		return nil, status.Errorf(codes.NotFound, "user with id %d not found", req.UserId)
	}

	delete(s.users, req.UserId)

	log.Printf("Deleted user ID: %d", req.UserId)

	return &emptypb.Empty{}, nil
}

// Authenticate authenticates a user and returns a token
func (s *UserServer) Authenticate(ctx context.Context, req *userv1.AuthRequest) (*userv1.AuthResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "username and password are required")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// ユーザー検索
	var user *userv1.User
	for _, u := range s.users {
		if u.Username == req.Username {
			user = u
			break
		}
	}

	if user == nil {
		return nil, status.Error(codes.Unauthenticated, "invalid username or password")
	}

	// パスワード検証（実際はハッシュ検証）
	// デモ用: パスワードは "password123" で固定
	if req.Password != "password123" {
		return nil, status.Error(codes.Unauthenticated, "invalid username or password")
	}

	// トークン生成（実際はJWT等を使用）
	accessToken := fmt.Sprintf("token_%s_%d", user.Username, time.Now().Unix())
	refreshToken := fmt.Sprintf("refresh_%s_%d", user.Username, time.Now().Unix())

	return &userv1.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    3600, // 1時間
		User:         user,
	}, nil
}

// Helper function
func contains(s, substr string) bool {
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
