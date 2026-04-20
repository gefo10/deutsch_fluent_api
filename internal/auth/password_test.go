package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword_And_CheckPassword(t *testing.T) {
	tests := []struct {
		name        string
		password    string
		checkWith   string
		wantHashErr bool
		wantMatch   bool
	}{
		{
			name:      "correct password matches hash",
			password:  "secureP@ssw0rd!",
			checkWith: "secureP@ssw0rd!",
			wantMatch: true,
		},
		{
			name:      "wrong password does not match hash",
			password:  "secureP@ssw0rd!",
			checkWith: "wrongPassword",
			wantMatch: false,
		},
		{
			name:      "empty password can be hashed and checked",
			password:  "",
			checkWith: "",
			wantMatch: true,
		},
		{
			name:      "empty check against non-empty hash does not match",
			password:  "realPassword",
			checkWith: "",
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPassword(tt.password)
			if tt.wantHashErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotEmpty(t, hash)
			assert.NotEqual(t, tt.password, hash, "hash must differ from plaintext")

			err = CheckPassword(tt.checkWith, hash)
			if tt.wantMatch {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestHashPassword_ProducesDifferentHashes(t *testing.T) {
	hash1, err := HashPassword("samePassword")
	require.NoError(t, err)

	hash2, err := HashPassword("samePassword")
	require.NoError(t, err)

	assert.NotEqual(t, hash1, hash2, "bcrypt must produce unique hashes due to random salt")
}
