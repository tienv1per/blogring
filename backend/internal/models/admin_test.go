package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdmin_TableName(t *testing.T) {
	admin := Admin{}
	assert.Equal(t, "admins", admin.TableName())
}

func TestAdmin_SetPassword(t *testing.T) {
	admin := &Admin{}
	err := admin.SetPassword("TestPassword123")
	require.NoError(t, err)
	assert.NotEmpty(t, admin.PasswordHash)
	assert.NotEqual(t, "TestPassword123", admin.PasswordHash)
}

func TestAdmin_CheckPassword_Correct(t *testing.T) {
	admin := &Admin{}
	err := admin.SetPassword("CorrectPassword")
	require.NoError(t, err)

	assert.True(t, admin.CheckPassword("CorrectPassword"))
}

func TestAdmin_CheckPassword_Wrong(t *testing.T) {
	admin := &Admin{}
	err := admin.SetPassword("CorrectPassword")
	require.NoError(t, err)

	assert.False(t, admin.CheckPassword("WrongPassword"))
}

func TestAdmin_CheckPassword_Empty(t *testing.T) {
	admin := &Admin{}
	err := admin.SetPassword("SomePassword")
	require.NoError(t, err)

	assert.False(t, admin.CheckPassword(""))
}

func TestAdmin_SetPassword_Uniqueness(t *testing.T) {
	admin1 := &Admin{}
	admin2 := &Admin{}

	_ = admin1.SetPassword("SamePassword")
	_ = admin2.SetPassword("SamePassword")

	// bcrypt generates different hashes for the same password due to salt
	assert.NotEqual(t, admin1.PasswordHash, admin2.PasswordHash)
}
