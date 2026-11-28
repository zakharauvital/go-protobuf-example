package userfile_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	userv1 "github.com/zakharauvital/go-protobuf-example/gen/user/v1"
	"github.com/zakharauvital/go-protobuf-example/internal/userfile"
)

func TestWriteThenReadReturnsSameUser(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.bin")
	want := &userv1.User{
		Id:         42,
		Name:       "Ivan",
		Email:      "ivan@example.com",
		Role:       userv1.Role_ROLE_ADMIN,
		Tags:       []string{"vip", "beta"},
		Attributes: map[string]string{"lang": "ru"},
		Address:    &userv1.Address{City: "Minsk", Street: "Nezavisimosti 1"},
		CreatedAt:  timestamppb.New(time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)),
		Phone:      new("+375291234567"),
		Contact:    &userv1.User_Telegram{Telegram: "@ivan"},
	}

	require.NoError(t, userfile.Write(path, want))
	got, err := userfile.Read(path)

	require.NoError(t, err)
	require.Empty(t, cmp.Diff(want, got, protocmp.Transform()))
}

func TestWriteEmptyUserCreatesEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.bin")

	require.NoError(t, userfile.Write(path, &userv1.User{}))
	info, err := os.Stat(path)

	require.NoError(t, err)
	require.Zero(t, info.Size())
}

func TestReadEmptyFileReturnsUserWithDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.bin")
	require.NoError(t, os.WriteFile(path, nil, 0o600))

	got, err := userfile.Read(path)

	require.NoError(t, err)
	require.Empty(t, cmp.Diff(&userv1.User{}, got, protocmp.Transform()))
	require.Nil(t, got.Phone)
}

func TestReadMissingFileReturnsNotExistError(t *testing.T) {
	_, err := userfile.Read(filepath.Join(t.TempDir(), "missing.bin"))

	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestReadCorruptedFileReturnsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.bin")
	require.NoError(t, os.WriteFile(path, []byte{0xff, 0xff, 0xff}, 0o600))

	_, err := userfile.Read(path)

	require.ErrorContains(t, err, "unmarshal user")
}

func TestWriteToMissingDirectoryReturnsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "user.bin")

	err := userfile.Write(path, &userv1.User{Id: 1})

	require.ErrorIs(t, err, fs.ErrNotExist)
}
