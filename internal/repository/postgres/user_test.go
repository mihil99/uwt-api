package postgres_test

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedTestDbUser(t *testing.T) ([]domain.User, error) {
	ctx := context.Background()
	const insertCount = 100

	queryStr := `
		INSERT INTO users DEFAULT VALUES
		RETURNING id, email, password_hash, auth_type, created_at, updated_at, deleted_at
	`

	batch := &pgx.Batch{}

	for range insertCount {
		batch.Queue(queryStr)
	}

	br := testDbPool.SendBatch(ctx, batch)
	defer br.Close()

	insertedUsers := make([]domain.User, 0, insertCount)

	for range insertCount {
		rows, err := br.Query()
		if err != nil {
			t.Fatalf("Error while setting up db: %v\n", err)
		}
		insertedUser, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
		if err != nil {
			t.Fatalf("Error while setting up db: %v\n", err)
		}
		insertedUsers = append(insertedUsers, insertedUser)
	}

	if err := br.Close(); err != nil {
		return nil, err
	}
	return insertedUsers, nil
}

func TestUserRepository_Create(t *testing.T) {
	ctx := context.Background()
	u := postgres.NewUserRepository(testDbPool)
	t.Run("Creating user should work", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)

		require.NoError(t, err, "Creation should work")
		assert.NotNil(t, user, "User should exist")
		assert.NotNil(t, user.Id, "Id should be filled in after insertion")

		foundUser, err := u.GetById(ctx, user.Id)
		require.NoError(t, err)
		assert.NotNil(t, foundUser)
		assert.EqualValues(t, user, *foundUser, "Created and db user should match")
	})
}

func TestUserRepository_GetById(t *testing.T) {
	ctx := context.Background()
	u := postgres.NewUserRepository(testDbPool)
	t.Run("should get an existing user", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)

		require.NoError(t, err, "Creation should work")
		assert.NotNil(t, user, "User should exist")
		assert.NotNil(t, user.Id, "Id should be filled in after insertion")

		foundUser, err := u.GetById(ctx, user.Id)
		require.NoError(t, err, "shouldn't throw error when user exists")
		assert.NotNil(t, foundUser, "User shouldn't be nil")
		assert.NotNil(t, foundUser.Id, "UserId should be filled in on found user")
	})
	t.Run("should return error for non-existent id", func(t *testing.T) {
		cleanTables(t)
		_, err := u.GetById(ctx, 9999999)
		assert.Error(t, err, "should throw error for non-existent id")
	})
	t.Run("should return error for deleted user", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "should not throw error when creating")
		require.NotNil(t, user.Id, "id should be filled in after creating")

		err = u.Delete(ctx, user.Id)
		require.NoError(t, err, "shouldn't throw error when deleting")

		foundUser, err := u.GetById(ctx, user.Id)
		assert.Nil(t, foundUser, "foundUser should be nil")
		assert.Error(t, err, "should return error for deleted user")
	})
}

func TestUserRepository_Update(t *testing.T) {
	ctx := context.Background()
	u := postgres.NewUserRepository(testDbPool)

	t.Run("Updates user fields successfully", func(t *testing.T) {
		cleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("before@example.com"),
			PasswordHash: helpers.StrPtr("before-hash"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before update")

		updatedEmail := "after@example.com"
		updatedPasswordHash := "after-hash"
		updatedAuthType := domain.AuthTypeGoogle
		patch := domain.UserPatch{
			Email:        &updatedEmail,
			PasswordHash: &updatedPasswordHash,
			AuthType:     &updatedAuthType,
		}

		updatedUser, err := u.Update(ctx, user.Id, &patch)
		require.NoError(t, err, "Update should succeed")
		require.NotNil(t, updatedUser, "Updated user should not be nil")
		require.NotNil(t, updatedUser.Email, "Email should not be nil")
		require.NotNil(t, updatedUser.PasswordHash, "PasswordHash should not be nil")
		assert.Equal(t, updatedEmail, *updatedUser.Email)
		assert.Equal(t, updatedPasswordHash, *updatedUser.PasswordHash)
		assert.Equal(t, updatedAuthType, updatedUser.AuthType)

		foundUser, err := u.GetById(ctx, user.Id)
		require.NoError(t, err, "Should fetch updated user")
		assert.EqualValues(t, updatedUser, foundUser)
	})

	t.Run("Updates only provided fields", func(t *testing.T) {
		cleanTables(t)

		user := domain.User{
			Email:        helpers.StrPtr("unchanged@example.com"),
			PasswordHash: helpers.StrPtr("unchanged-hash"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before update")

		nextEmail := "new@example.com"
		patch := domain.UserPatch{
			Email: &nextEmail,
		}

		updatedUser, err := u.Update(ctx, user.Id, &patch)
		require.NoError(t, err, "Partial update should succeed")
		require.NotNil(t, updatedUser, "Updated user should not be nil")
		require.NotNil(t, updatedUser.Email, "Email should not be nil")
		require.NotNil(t, updatedUser.PasswordHash, "PasswordHash should remain set")
		assert.Equal(t, nextEmail, *updatedUser.Email)
		assert.Equal(t, "unchanged-hash", *updatedUser.PasswordHash)
		assert.Equal(t, domain.AuthTypeBasic, updatedUser.AuthType)
	})

	t.Run("Returns error for non-existent user", func(t *testing.T) {
		cleanTables(t)
		patch := domain.UserPatch{
			Email: helpers.StrPtr("does-not-matter@example.com"),
		}
		updatedUser, err := u.Update(ctx, 9999999, &patch)
		assert.Nil(t, updatedUser, "Updated user should be nil")
		assert.Error(t, err, "Should return error for non-existent user")
		assert.True(t, errors.Is(err, repository.ErrNotFound), "Should map to ErrNotFound")
	})

	t.Run("Returns error for soft-deleted user", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{
			Email:        helpers.StrPtr("deleted@example.com"),
			PasswordHash: helpers.StrPtr("deleted-hash"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before deletion")
		err = u.Delete(ctx, user.Id)
		require.NoError(t, err, "Delete should succeed")

		patch := domain.UserPatch{
			Email: helpers.StrPtr("after-delete@example.com"),
		}
		updatedUser, err := u.Update(ctx, user.Id, &patch)
		assert.Nil(t, updatedUser, "Updated user should be nil")
		assert.Error(t, err, "Should return error for deleted user")
		assert.True(t, errors.Is(err, repository.ErrNotFound), "Deleted user should map to ErrNotFound")
	})

	t.Run("Returns conflict on duplicate email", func(t *testing.T) {
		cleanTables(t)
		first := domain.User{
			Email:        helpers.StrPtr("first@example.com"),
			PasswordHash: helpers.StrPtr("first-hash"),
			AuthType:     domain.AuthTypeBasic,
		}
		second := domain.User{
			Email:        helpers.StrPtr("second@example.com"),
			PasswordHash: helpers.StrPtr("second-hash"),
			AuthType:     domain.AuthTypeBasic,
		}
		err := u.Create(ctx, &first)
		require.NoError(t, err)
		err = u.Create(ctx, &second)
		require.NoError(t, err)

		patch := domain.UserPatch{
			Email: helpers.StrPtr("first@example.com"),
		}
		updatedUser, err := u.Update(ctx, second.Id, &patch)
		assert.Nil(t, updatedUser, "Updated user should be nil on conflict")
		assert.Error(t, err, "Should return conflict for duplicate email")
		assert.True(t, errors.Is(err, repository.ErrConflict), "Should map to ErrConflict")
	})
}

func TestUserRepository_List(t *testing.T) {
	ctx := context.Background()
	u := postgres.NewUserRepository(testDbPool)
	t.Run("Returns all users from in default case: 1 - 50", func(t *testing.T) {
		cleanTables(t)
		seedTestDbUser(t)
		users, err := u.List(ctx, nil, nil)
		require.NoError(t, err, "Error fetching list of exercises")
		assert.Len(t, users, 50)
		for i, user := range users {
			assert.Equal(t, uint64(i+1), user.Id)
		}
	})
	t.Run("Returns users with right offset and limit", func(t *testing.T) {
		cleanTables(t)
		seedTestDbUser(t)
		users, err := u.List(ctx, helpers.UintPtr(20), helpers.UintPtr(10))
		require.NoError(t, err, "Error fetching list of users")
		require.NotNil(t, users, "Users should be returned after fetching list")
		assert.Len(t, users, 20, "Length should be 20")
		for i, user := range users {
			assert.Equal(t, uint64(i+11), user.Id)
		}
	})
	t.Run("Returns empty list if no users found", func(t *testing.T) {
		cleanTables(t)
		users, err := u.List(ctx, nil, helpers.UintPtr(99999))
		require.NoError(t, err, "getting non-existent list of users shouldn't throw error")
		require.NotNil(t, users, "Users shouldn't be nil after fetching list")
		assert.Len(t, users, 0, "Length should be 0")
	})
	t.Run("Orders results consistently by id", func(t *testing.T) {
		cleanTables(t)
		seedTestDbUser(t)
		users, err := u.List(ctx, nil, nil)
		require.NoError(t, err, "Should return exercises")
		require.NotNil(t, users, "Should return exercises")
		assert.Len(t, users, 50, "Length of results should be 50")
		assert.True(t, sort.SliceIsSorted(users, func(i, j int) bool {
			return users[i].Id < users[j].Id
		}))
	})
}

func TestUserRepository_Delete(t *testing.T) {
	ctx := context.Background()
	u := postgres.NewUserRepository(testDbPool)
	t.Run("Deletes user successfully", func(t *testing.T) {
		cleanTables(t)
		ex := domain.User{}
		err := u.Create(ctx, &ex)
		require.NoError(t, err, "Failed creating user to delete")
		require.NotNil(t, ex.Id, "Created user should have an Id")

		err = u.Delete(ctx, ex.Id)
		require.NoError(t, err, "Deleting user should work")

		// Using direct db query since GetById will filter on deleted_at = null
		var deletedAt time.Time
		testDbPool.QueryRow(ctx, `SELECT deleted_at FROM users WHERE id=$1`, ex.Id).Scan(&deletedAt)

		assert.NotNil(t, deletedAt, "DeletedAt should be filled in, and user should still exist in db")
	})
	t.Run("Returns error when exercise not found", func(t *testing.T) {
		cleanTables(t)
		err := u.Delete(ctx, 99999)
		assert.Error(t, err, "Delete shouldn't work on non-existent user")
	})
	t.Run("Returns error when id is invalid", func(t *testing.T) {
		cleanTables(t)
		err := u.Delete(ctx, 0)
		assert.Error(t, err, "Delete shouldn't work on invalid user id")
	})
}
