package userfile

import (
	"fmt"
	"os"

	"google.golang.org/protobuf/proto"

	userv1 "github.com/zakharauvital/go-protobuf-example/gen/user/v1"
)

func Write(path string, user *userv1.User) error {
	data, err := proto.Marshal(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}

	if err = os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}

func Read(path string) (*userv1.User, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	user := &userv1.User{}
	if err = proto.Unmarshal(data, user); err != nil {
		return nil, fmt.Errorf("unmarshal user: %w", err)
	}

	return user, nil
}
