package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	userv1 "github.com/zakharauvital/go-protobuf-example/gen/user/v1"
	"github.com/zakharauvital/go-protobuf-example/internal/userfile"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	user := &userv1.User{
		Id:         42,
		Name:       "Ivan",
		Email:      "ivan@example.com",
		Role:       userv1.Role_ROLE_ADMIN,
		Tags:       []string{"vip", "beta"},
		Attributes: map[string]string{"lang": "ru"},
		Address:    &userv1.Address{City: "Minsk", Street: "Nezavisimosti 1"},
		CreatedAt:  timestamppb.New(time.Now().UTC().Truncate(time.Second)),
		Phone:      new("+375291234567"),
		Contact:    &userv1.User_Telegram{Telegram: "@ivan"},
	}

	dir, err := os.MkdirTemp("", "protobuf-example")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "user.bin")
	if err = userfile.Write(path, user); err != nil {
		return err
	}

	restored, err := userfile.Read(path)
	if err != nil {
		return err
	}

	binary, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read binary file: %w", err)
	}

	jsonData, err := protojson.MarshalOptions{Multiline: true}.Marshal(restored)
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	compactJSON, err := protojson.Marshal(restored)
	if err != nil {
		return fmt.Errorf("marshal compact json: %w", err)
	}

	fmt.Printf("restored equals original: %t\n", proto.Equal(user, restored))
	fmt.Printf("binary size: %d bytes, json size: %d bytes\n", len(binary), len(compactJSON))
	fmt.Printf("binary file %s:\n%s", filepath.Base(path), hex.Dump(binary))
	fmt.Printf("json:\n%s\n", jsonData)
	fmt.Printf("contact: %T\n", restored.GetContact())

	return nil
}
