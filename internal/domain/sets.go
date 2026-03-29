// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"
)

// Set represents a mutable set reference row.
// Type/SetInformation/Hash are loaded from the referenced set_information row.
type Set struct {
	Id               uint64          `db:"id"`
	SetInformationId uint64          `db:"set_information_id"`
	Type             SetType         `db:"type"`
	SetInformation   json.RawMessage `db:"set_information"`
	Hash             string          `db:"hash"`
	CreatedAt        time.Time       `db:"created_at"`
	UpdatedAt        time.Time       `db:"updated_at"`
	DeletedAt        *time.Time      `db:"deleted_at"`
}

// SetInformationRecord is the immutable, deduplicated payload row.
type SetInformationRecord struct {
	Id             uint64          `db:"id"`
	Type           SetType         `db:"type"`
	SetInformation json.RawMessage `db:"set_information"`
	Hash           string          `db:"hash"`
	CreatedAt      time.Time       `db:"created_at"`
}

// SetUri is the URI parameter binding for set endpoints.
type SetUri struct {
	Id Id `uri:"setId" binding:"required"`
}

// SetCreate is the request DTO for creating a set.
type SetCreate struct {
	Type           SetType         `json:"setType" binding:"required"`
	SetInformation json.RawMessage `json:"setInformation" binding:"required"`
}

// SetUpdate is the request DTO for updating a set.
// Update is implemented as copy-on-write by changing set_information_id.
type SetUpdate struct {
	Type           SetType         `json:"setType" binding:"required"`
	SetInformation json.RawMessage `json:"setInformation" binding:"required"`
}

// SetResponse is the response DTO for set retrieval operations.
type SetResponse struct {
	Id             Id              `json:"id"`
	Type           SetType         `json:"setType"`
	SetInformation json.RawMessage `json:"setInformation"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

// SetMetric represents one set prescription (e.g. 8 reps at 80kg).
type SetMetric struct {
	Reps   uint16   `json:"reps"`
	Weight *float64 `json:"weight,omitempty"`
}

// StraightSetInformation is the set_information payload for STRAIGHT sets.
type StraightSetInformation struct {
	Sets []SetMetric `json:"sets"`
}

// DropSetInformation is the set_information payload for DROP sets.
type DropSetInformation struct {
	Initial SetMetric   `json:"initial"`
	Drops   []SetMetric `json:"drops"`
}

// SuperSetRound holds one round for a SUPER set.
type SuperSetRound struct {
	Exercise1 SetMetric  `json:"exercise1"`
	Exercise2 SetMetric  `json:"exercise2"`
	Exercise3 *SetMetric `json:"exercise3,omitempty"`
}

// SuperSetInformation is the set_information payload for SUPER sets.
type SuperSetInformation struct {
	Rounds []SuperSetRound `json:"rounds"`
}

// PyramidSetInformation is the set_information payload for PYRAMID sets.
type PyramidSetInformation struct {
	Ascending  []SetMetric `json:"ascending"`
	Descending []SetMetric `json:"descending,omitempty"`
}

// SetRepository defines data access operations for set entities.
type SetRepository interface {
	Create(ctx context.Context, set *Set) error
	GetById(ctx context.Context, id uint64) (*Set, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]*Set, error)
	Update(ctx context.Context, id uint64, setInformationId uint64) (*Set, error)
	Delete(ctx context.Context, id uint64) error

	GetSetInformationByHash(ctx context.Context, hash string) (*SetInformationRecord, error)
	CreateSetInformation(ctx context.Context, info *SetInformationRecord) error

	WithTx(tx pgx.Tx) SetRepository
}

// SetService defines business logic operations for set entities.
type SetService interface {
	Create(ctx context.Context, set *SetCreate) (*SetResponse, error)
	GetById(ctx context.Context, id uint64) (*SetResponse, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]SetResponse, error)
	Update(ctx context.Context, id uint64, set *SetUpdate) (*SetResponse, error)
	Delete(ctx context.Context, id uint64) error
}

// NormalizeSetInformation validates set_information for the given set type
// and returns a canonical JSON representation (stable key order, no extra whitespace).
func NormalizeSetInformation(setType SetType, raw json.RawMessage) (json.RawMessage, error) {
	if setType == SetTypeUnknown {
		return nil, errors.New("setType is required")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, errors.New("setInformation is required")
	}

	switch setType {
	case SetTypeStraight:
		var payload StraightSetInformation
		if err := decodeStrict(raw, &payload); err != nil {
			return nil, fmt.Errorf("invalid STRAIGHT setInformation: %w", err)
		}
		if len(payload.Sets) == 0 {
			return nil, errors.New("STRAIGHT setInformation.sets must contain at least 1 entry")
		}
		for i, set := range payload.Sets {
			if err := validateSetMetric(set); err != nil {
				return nil, fmt.Errorf("STRAIGHT setInformation.sets[%d]: %w", i, err)
			}
		}
	case SetTypeDrop:
		var payload DropSetInformation
		if err := decodeStrict(raw, &payload); err != nil {
			return nil, fmt.Errorf("invalid DROP setInformation: %w", err)
		}
		if err := validateSetMetric(payload.Initial); err != nil {
			return nil, fmt.Errorf("DROP setInformation.initial: %w", err)
		}
		if len(payload.Drops) == 0 {
			return nil, errors.New("DROP setInformation.drops must contain at least 1 entry")
		}
		for i, drop := range payload.Drops {
			if err := validateSetMetric(drop); err != nil {
				return nil, fmt.Errorf("DROP setInformation.drops[%d]: %w", i, err)
			}
		}
	case SetTypeSuper:
		var payload SuperSetInformation
		if err := decodeStrict(raw, &payload); err != nil {
			return nil, fmt.Errorf("invalid SUPER setInformation: %w", err)
		}
		if len(payload.Rounds) == 0 {
			return nil, errors.New("SUPER setInformation.rounds must contain at least 1 entry")
		}
		for i, round := range payload.Rounds {
			if err := validateSetMetric(round.Exercise1); err != nil {
				return nil, fmt.Errorf("SUPER setInformation.rounds[%d].exercise1: %w", i, err)
			}
			if err := validateSetMetric(round.Exercise2); err != nil {
				return nil, fmt.Errorf("SUPER setInformation.rounds[%d].exercise2: %w", i, err)
			}
			if round.Exercise3 != nil {
				if err := validateSetMetric(*round.Exercise3); err != nil {
					return nil, fmt.Errorf("SUPER setInformation.rounds[%d].exercise3: %w", i, err)
				}
			}
		}
	case SetTypePyramid:
		var payload PyramidSetInformation
		if err := decodeStrict(raw, &payload); err != nil {
			return nil, fmt.Errorf("invalid PYRAMID setInformation: %w", err)
		}
		if len(payload.Ascending) == 0 {
			return nil, errors.New("PYRAMID setInformation.ascending must contain at least 1 entry")
		}
		for i, set := range payload.Ascending {
			if err := validateSetMetric(set); err != nil {
				return nil, fmt.Errorf("PYRAMID setInformation.ascending[%d]: %w", i, err)
			}
		}
		for i, set := range payload.Descending {
			if err := validateSetMetric(set); err != nil {
				return nil, fmt.Errorf("PYRAMID setInformation.descending[%d]: %w", i, err)
			}
		}
	default:
		return nil, fmt.Errorf("unsupported setType %q", setType.String())
	}

	canonical, err := canonicalizeJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid setInformation JSON: %w", err)
	}
	return canonical, nil
}

// HashSetConfiguration creates a deterministic SHA-256 hash for set type + setInformation.
func HashSetConfiguration(setType SetType, setInformation json.RawMessage) (string, error) {
	canonical, err := canonicalizeJSON(setInformation)
	if err != nil {
		return "", fmt.Errorf("cannot hash invalid setInformation JSON: %w", err)
	}

	payload := struct {
		Type           SetType         `json:"type"`
		SetInformation json.RawMessage `json:"setInformation"`
	}{
		Type:           setType,
		SetInformation: canonical,
	}
	serialized, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(serialized)
	return hex.EncodeToString(hash[:]), nil
}

func validateSetMetric(metric SetMetric) error {
	if metric.Reps == 0 {
		return errors.New("reps must be greater than 0")
	}
	if metric.Weight != nil && *metric.Weight < 0 {
		return errors.New("weight cannot be negative")
	}
	return nil
}

func decodeStrict(raw json.RawMessage, target any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing JSON values")
		}
		return err
	}
	return nil
}

func canonicalizeJSON(raw json.RawMessage) (json.RawMessage, error) {
	var payload any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	canonical, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return canonical, nil
}
