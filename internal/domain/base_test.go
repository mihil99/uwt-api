package domain_test

import (
	"encoding/json"
	"testing"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdMarshalJSONObfuscatesInterfaceValues(t *testing.T) {
	require.NoError(t, obfuscation.InitObfuscator(1580030173, 59260789))

	raw, err := json.Marshal(map[string]any{
		"id": domain.Id(123),
	})
	require.NoError(t, err)

	var decoded map[string]domain.Id
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, domain.Id(123), decoded["id"])
	assert.NotEqual(t, `{"id":123}`, string(raw))
}
