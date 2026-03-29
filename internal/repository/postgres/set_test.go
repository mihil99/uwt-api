package postgres_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetRepository_SetInformation(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewSetRepository(testDbPool)

	t.Run("Creates and retrieves set information by hash", func(t *testing.T) {
		cleanTables(t)

		payload := json.RawMessage(`{"sets":[{"reps":8,"weight":100}]}`)
		hash, err := domain.HashSetConfiguration(domain.SetTypeStraight, payload)
		require.NoError(t, err)

		info := domain.SetInformationRecord{
			Type:           domain.SetTypeStraight,
			SetInformation: payload,
			Hash:           hash,
		}
		require.NoError(t, r.CreateSetInformation(ctx, &info))
		assert.NotZero(t, info.Id)

		found, err := r.GetSetInformationByHash(ctx, hash)
		require.NoError(t, err)
		assert.Equal(t, info.Id, found.Id)
		assert.Equal(t, domain.SetTypeStraight, found.Type)
		assert.JSONEq(t, string(payload), string(found.SetInformation))
	})

	t.Run("Returns conflict on duplicate hash", func(t *testing.T) {
		cleanTables(t)

		payload := json.RawMessage(`{"sets":[{"reps":10}]}`)
		hash, err := domain.HashSetConfiguration(domain.SetTypeStraight, payload)
		require.NoError(t, err)

		first := domain.SetInformationRecord{
			Type:           domain.SetTypeStraight,
			SetInformation: payload,
			Hash:           hash,
		}
		require.NoError(t, r.CreateSetInformation(ctx, &first))

		second := domain.SetInformationRecord{
			Type:           domain.SetTypeStraight,
			SetInformation: payload,
			Hash:           hash,
		}
		err = r.CreateSetInformation(ctx, &second)
		assert.ErrorIs(t, err, repository.ErrConflict)
	})
}

func TestSetRepository_CreateGetUpdateDelete(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewSetRepository(testDbPool)

	t.Run("Creates set row, updates set_information pointer, and soft deletes", func(t *testing.T) {
		cleanTables(t)

		infoA := createSetInformationRecord(t, r, ctx, domain.SetTypeStraight, json.RawMessage(`{"sets":[{"reps":8}]}`))
		infoB := createSetInformationRecord(t, r, ctx, domain.SetTypeDrop, json.RawMessage(`{"initial":{"reps":8},"drops":[{"reps":6}]}`))

		set := domain.Set{SetInformationId: infoA.Id}
		require.NoError(t, r.Create(ctx, &set))
		assert.NotZero(t, set.Id)

		found, err := r.GetById(ctx, set.Id)
		require.NoError(t, err)
		assert.Equal(t, infoA.Id, found.SetInformationId)
		assert.Equal(t, domain.SetTypeStraight, found.Type)
		assert.JSONEq(t, string(infoA.SetInformation), string(found.SetInformation))

		updated, err := r.Update(ctx, set.Id, infoB.Id)
		require.NoError(t, err)
		assert.Equal(t, infoB.Id, updated.SetInformationId)
		assert.Equal(t, domain.SetTypeDrop, updated.Type)
		assert.JSONEq(t, string(infoB.SetInformation), string(updated.SetInformation))

		list, err := r.List(ctx, nil, nil)
		require.NoError(t, err)
		assert.Len(t, list, 1)
		assert.Equal(t, set.Id, list[0].Id)

		require.NoError(t, r.Delete(ctx, set.Id))
		_, err = r.GetById(ctx, set.Id)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})
}

func TestSetRepository_WithTx(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewSetRepository(testDbPool)

	t.Run("Rolls back writes when transaction is rolled back", func(t *testing.T) {
		cleanTables(t)

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err)
		txRepo := r.WithTx(tx)

		info := domain.SetInformationRecord{
			Type:           domain.SetTypeStraight,
			SetInformation: json.RawMessage(`{"sets":[{"reps":8}]}`),
			Hash:           "tx_hash_rollback",
		}
		require.NoError(t, txRepo.CreateSetInformation(ctx, &info))

		set := domain.Set{SetInformationId: info.Id}
		require.NoError(t, txRepo.Create(ctx, &set))
		setID := set.Id

		require.NoError(t, tx.Rollback(ctx))

		_, err = r.GetById(ctx, setID)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Persists writes when transaction is committed", func(t *testing.T) {
		cleanTables(t)

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err)
		txRepo := r.WithTx(tx)

		info := domain.SetInformationRecord{
			Type:           domain.SetTypeStraight,
			SetInformation: json.RawMessage(`{"sets":[{"reps":6}]}`),
			Hash:           "tx_hash_commit",
		}
		require.NoError(t, txRepo.CreateSetInformation(ctx, &info))

		set := domain.Set{SetInformationId: info.Id}
		require.NoError(t, txRepo.Create(ctx, &set))
		setID := set.Id

		require.NoError(t, tx.Commit(ctx))

		found, err := r.GetById(ctx, setID)
		require.NoError(t, err)
		assert.Equal(t, setID, found.Id)
		assert.Equal(t, info.Id, found.SetInformationId)
	})
}

func createSetInformationRecord(
	t *testing.T,
	r domain.SetRepository,
	ctx context.Context,
	setType domain.SetType,
	payload json.RawMessage,
) domain.SetInformationRecord {
	t.Helper()

	hash, err := domain.HashSetConfiguration(setType, payload)
	require.NoError(t, err)

	info := domain.SetInformationRecord{
		Type:           setType,
		SetInformation: payload,
		Hash:           hash,
	}
	require.NoError(t, r.CreateSetInformation(ctx, &info))
	return info
}
