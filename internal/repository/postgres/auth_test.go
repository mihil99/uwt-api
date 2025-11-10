package postgres_test

import (
	"context"
	"testing"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthRepository_GetPasswordHashAndIdByEmail(t *testing.T) {
	ctx := context.Background()
	authRepo := postgres.NewAuthRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)

	t.Run("Returns password hash and ID for valid email", func(t *testing.T) {
		CleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("test@example.com"),
			PasswordHash: helpers.StrPtr("hashed_password_123"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := userRepo.Create(ctx, &user)
		require.NoError(t, err, "Failed creating user for test")
		require.NotNil(t, user.Id, "User ID should be populated")

		passwordHash, userId, err := authRepo.GetPasswordHashAndIdByEmail(ctx, "test@example.com")
		require.NoError(t, err, "Should not error for valid email")
		require.NotNil(t, passwordHash, "Password hash should not be nil")
		require.NotNil(t, userId, "User ID should not be nil")
		assert.Equal(t, "hashed_password_123", *passwordHash)
		assert.Equal(t, user.Id, *userId)
	})

	t.Run("Returns error for non-existent email", func(t *testing.T) {
		CleanTables(t)

		passwordHash, userId, err := authRepo.GetPasswordHashAndIdByEmail(ctx, "nonexistent@example.com")
		assert.Error(t, err, "Should error for non-existent email")
		assert.Nil(t, passwordHash, "Password hash should be nil")
		assert.Nil(t, userId, "User ID should be nil")
	})

	t.Run("Returns error for deleted user", func(t *testing.T) {
		CleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("deleted@example.com"),
			PasswordHash: helpers.StrPtr("hashed_password_456"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := userRepo.Create(ctx, &user)
		require.NoError(t, err, "Failed creating user for test")

		err = userRepo.Delete(ctx, user.Id)
		require.NoError(t, err, "Failed soft-deleting user for test")

		passwordHash, userId, err := authRepo.GetPasswordHashAndIdByEmail(ctx, "deleted@example.com")
		assert.Error(t, err, "Should error for deleted user")
		assert.Nil(t, passwordHash, "Password hash should be nil for deleted user")
		assert.Nil(t, userId, "User ID should be nil for deleted user")
	})
}

func TestAuthRepository_StoreRefreshTokenHash(t *testing.T) {
	ctx := context.Background()
	authRepo := postgres.NewAuthRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)

	t.Run("Stores refresh token hash successfully", func(t *testing.T) {
		CleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("user@example.com"),
			PasswordHash: helpers.StrPtr("hashed_password"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := userRepo.Create(ctx, &user)
		require.NoError(t, err, "Failed creating user for test")

		tokenHash := "token_hash_abc123"
		err = authRepo.StoreRefreshTokenHash(ctx, user.Id, tokenHash)
		assert.NoError(t, err, "Should store token hash successfully")

		// Verify we can retrieve it
		retrievedUserId, refreshTokenId, err := authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, tokenHash)
		require.NoError(t, err, "Should retrieve stored token")
		assert.Equal(t, user.Id, *retrievedUserId)
		assert.NotNil(t, refreshTokenId)
	})

	t.Run("Can store multiple tokens for same user", func(t *testing.T) {
		CleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("multitoken@example.com"),
			PasswordHash: helpers.StrPtr("hashed_password"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := userRepo.Create(ctx, &user)
		require.NoError(t, err, "Failed creating user for test")

		token1 := "token_hash_1"
		token2 := "token_hash_2"

		err = authRepo.StoreRefreshTokenHash(ctx, user.Id, token1)
		require.NoError(t, err, "Should store first token")

		err = authRepo.StoreRefreshTokenHash(ctx, user.Id, token2)
		require.NoError(t, err, "Should store second token")

		// Verify both tokens are retrievable
		userId1, _, err := authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, token1)
		require.NoError(t, err, "Should retrieve first token")
		assert.Equal(t, user.Id, *userId1)

		userId2, _, err := authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, token2)
		require.NoError(t, err, "Should retrieve second token")
		assert.Equal(t, user.Id, *userId2)
	})

	t.Run("Returns error for non-existent user", func(t *testing.T) {
		CleanTables(t)

		err := authRepo.StoreRefreshTokenHash(ctx, 99999, "some_token_hash")
		assert.Error(t, err, "Should error when storing token for non-existent user")
	})
}

func TestAuthRepository_GetUserIdAndRefreshTokenIdByRefreshTokenHash(t *testing.T) {
	ctx := context.Background()
	authRepo := postgres.NewAuthRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)

	t.Run("Returns user ID and token ID for valid token", func(t *testing.T) {
		CleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("tokenuser@example.com"),
			PasswordHash: helpers.StrPtr("hashed_password"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := userRepo.Create(ctx, &user)
		require.NoError(t, err, "Failed creating user for test")

		tokenHash := "valid_token_hash"
		err = authRepo.StoreRefreshTokenHash(ctx, user.Id, tokenHash)
		require.NoError(t, err, "Failed storing token for test")

		userId, refreshTokenId, err := authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, tokenHash)
		require.NoError(t, err, "Should retrieve token successfully")
		require.NotNil(t, userId, "User ID should not be nil")
		require.NotNil(t, refreshTokenId, "Refresh token ID should not be nil")
		assert.Equal(t, user.Id, *userId)
		assert.Greater(t, *refreshTokenId, uint64(0), "Refresh token ID should be positive")
	})

	t.Run("Returns error for non-existent token", func(t *testing.T) {
		CleanTables(t)

		userId, refreshTokenId, err := authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, "nonexistent_token")
		assert.Error(t, err, "Should error for non-existent token")
		assert.Nil(t, userId, "User ID should be nil")
		assert.Nil(t, refreshTokenId, "Refresh token ID should be nil")
	})

	t.Run("Returns error for expired token", func(t *testing.T) {
		CleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("expireduser@example.com"),
			PasswordHash: helpers.StrPtr("hashed_password"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := userRepo.Create(ctx, &user)
		require.NoError(t, err, "Failed creating user for test")

		// Insert an expired token directly into the database
		tokenHash := "expired_token_hash"
		_, err = testDbPool.Exec(ctx, `
			INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
			VALUES ($1, $2, NOW() - INTERVAL '1 day')
		`, user.Id, tokenHash)
		require.NoError(t, err, "Failed inserting expired token for test")

		userId, refreshTokenId, err := authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, tokenHash)
		assert.Error(t, err, "Should error for expired token")
		assert.Nil(t, userId, "User ID should be nil for expired token")
		assert.Nil(t, refreshTokenId, "Refresh token ID should be nil for expired token")
	})
}

func TestAuthRepository_DeleteRefreshTokenById(t *testing.T) {
	ctx := context.Background()
	authRepo := postgres.NewAuthRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)

	t.Run("Deletes refresh token successfully", func(t *testing.T) {
		CleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("deletetoken@example.com"),
			PasswordHash: helpers.StrPtr("hashed_password"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := userRepo.Create(ctx, &user)
		require.NoError(t, err, "Failed creating user for test")

		tokenHash := "token_to_delete"
		err = authRepo.StoreRefreshTokenHash(ctx, user.Id, tokenHash)
		require.NoError(t, err, "Failed storing token for test")

		// Get the refresh token ID
		_, refreshTokenId, err := authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, tokenHash)
		require.NoError(t, err, "Failed retrieving token for test")
		require.NotNil(t, refreshTokenId, "Refresh token ID should not be nil")

		// Delete the token
		err = authRepo.DeleteRefreshTokenById(ctx, *refreshTokenId)
		assert.NoError(t, err, "Should delete token successfully")

		// Verify token is deleted
		userId, tokenId, err := authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, tokenHash)
		assert.Error(t, err, "Should error when retrieving deleted token")
		assert.Nil(t, userId, "User ID should be nil after token deletion")
		assert.Nil(t, tokenId, "Token ID should be nil after token deletion")
	})

	t.Run("Returns error when deleting non-existent token", func(t *testing.T) {
		CleanTables(t)

		err := authRepo.DeleteRefreshTokenById(ctx, 99999)
		assert.Error(t, err, "Should error when deleting non-existent token")
	})
}

func TestAuthRepository_DeleteRefreshTokenByUserId(t *testing.T) {
	ctx := context.Background()
	authRepo := postgres.NewAuthRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)

	t.Run("Deletes all refresh tokens for user", func(t *testing.T) {
		CleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("deletealltokens@example.com"),
			PasswordHash: helpers.StrPtr("hashed_password"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := userRepo.Create(ctx, &user)
		require.NoError(t, err, "Failed creating user for test")

		// Store multiple tokens for the user
		token1 := "token_1"
		token2 := "token_2"
		token3 := "token_3"

		err = authRepo.StoreRefreshTokenHash(ctx, user.Id, token1)
		require.NoError(t, err, "Failed storing token 1")
		err = authRepo.StoreRefreshTokenHash(ctx, user.Id, token2)
		require.NoError(t, err, "Failed storing token 2")
		err = authRepo.StoreRefreshTokenHash(ctx, user.Id, token3)
		require.NoError(t, err, "Failed storing token 3")

		// Delete all tokens for user
		err = authRepo.DeleteRefreshTokenByUserId(ctx, user.Id)
		assert.NoError(t, err, "Should delete all user tokens successfully")

		// Verify all tokens are deleted
		_, _, err = authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, token1)
		assert.Error(t, err, "Token 1 should be deleted")

		_, _, err = authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, token2)
		assert.Error(t, err, "Token 2 should be deleted")

		_, _, err = authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, token3)
		assert.Error(t, err, "Token 3 should be deleted")
	})

	t.Run("Returns error when user has no tokens", func(t *testing.T) {
		CleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("notokens@example.com"),
			PasswordHash: helpers.StrPtr("hashed_password"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := userRepo.Create(ctx, &user)
		require.NoError(t, err, "Failed creating user for test")

		err = authRepo.DeleteRefreshTokenByUserId(ctx, user.Id)
		assert.Error(t, err, "Should error when user has no tokens to delete")
	})

	t.Run("Returns error for non-existent user", func(t *testing.T) {
		CleanTables(t)

		err := authRepo.DeleteRefreshTokenByUserId(ctx, 99999)
		assert.Error(t, err, "Should error when deleting tokens for non-existent user")
	})
}
